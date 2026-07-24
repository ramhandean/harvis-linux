package perception

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	a11yBusName    = "org.a11y.Bus"
	a11yBusPath    = "/org/a11y/bus"
	a11yBusIface   = "org.a11y.Bus"
	atspiIface     = "org.a11y.atspi.Accessible"
	atspiRootPath  = "/org/a11y/atspi/accessible/root"
	atspiBusName   = "org.a11y.atspi.Registry"
	atspiRootBus   = "org.a11y.atspi.Registry"
)

// ATSPINode represents a simplified UI element from the accessibility tree.
type ATSPINode struct {
	Role     string       `json:"role"`
	Name     string       `json:"name,omitempty"`
	ID       string       `json:"id,omitempty"` // D-Bus object path fragment
	Bounds   [4]int       `json:"bounds,omitempty"` // [x, y, width, height]
	Children []*ATSPINode `json:"children,omitempty"`
}

// WindowContext holds the active window's accessibility snapshot.
type WindowContext struct {
	App        string     `json:"app"`
	Window     string     `json:"window"`
	Focused    *ATSPINode `json:"focused,omitempty"`
	Children   []*ATSPINode `json:"children,omitempty"`
	CapturedAt time.Time  `json:"-"`
}

// ATSPIParser reads the AT-SPI2 accessibility tree via D-Bus.
type ATSPIParser struct {
	depthLimit   int
	cacheDuration time.Duration

	mu         sync.Mutex
	cache      *WindowContext
	cacheTime  time.Time
}

// NewATSPIParser creates a parser with the specified depth limit and cache duration.
func NewATSPIParser(depthLimit int, cacheDurationMs int) *ATSPIParser {
	return &ATSPIParser{
		depthLimit:   depthLimit,
		cacheDuration: time.Duration(cacheDurationMs) * time.Millisecond,
	}
}

// GetWindowContext returns the current active window's accessibility tree,
// using cache if available and fresh.
func (p *ATSPIParser) GetWindowContext() (*WindowContext, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.cache != nil && time.Since(p.cacheTime) < p.cacheDuration {
		return p.cache, nil
	}

	ctx, err := p.fetchWindowContext()
	if err != nil {
		return nil, err
	}

	p.cache = ctx
	p.cacheTime = time.Now()
	return ctx, nil
}

// ToJSON serializes a WindowContext to a compact JSON string.
func (wc *WindowContext) ToJSON() (string, error) {
	b, err := json.Marshal(wc)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// fetchWindowContext connects to AT-SPI2 and reads the active window tree.
func (p *ATSPIParser) fetchWindowContext() (*WindowContext, error) {
	// Step 1: Get the accessibility bus address from session bus
	sessionBus, err := dbus.SessionBus()
	if err != nil {
		return nil, fmt.Errorf("atspi: failed to connect to session bus: %w", err)
	}

	a11yObj := sessionBus.Object(a11yBusName, dbus.ObjectPath(a11yBusPath))
	var a11yAddr string
	if err := a11yObj.Call(a11yBusIface+".GetAddress", 0).Store(&a11yAddr); err != nil {
		return nil, fmt.Errorf("atspi: failed to get a11y bus address: %w", err)
	}

	// Step 2: Connect to the dedicated accessibility bus
	a11yBus, err := dbus.Connect(a11yAddr)
	if err != nil {
		return nil, fmt.Errorf("atspi: failed to connect to a11y bus: %w", err)
	}
	defer a11yBus.Close()

	// Step 3: Get root object and list applications
	root := a11yBus.Object(atspiRootBus, dbus.ObjectPath(atspiRootPath))

	// Get child count of root
	childCountVar, err := root.GetProperty(atspiIface + ".ChildCount")
	if err != nil {
		return nil, fmt.Errorf("atspi: failed to get root child count: %w", err)
	}
	childCount, ok := childCountVar.Value().(int32)
	if !ok {
		return nil, fmt.Errorf("atspi: unexpected child count type")
	}

	// Step 4: Find the focused application/window
	wc := &WindowContext{
		App:        "Unknown",
		Window:     "Unknown",
		CapturedAt: time.Now(),
	}

	for i := int32(0); i < childCount; i++ {
		var childPath dbus.ObjectPath
		var childBus string
		if err := root.Call(atspiIface+".GetChildAtIndex", 0, i).Store(&childBus, &childPath); err != nil {
			continue
		}

		appObj := a11yBus.Object(childBus, childPath)
		appName, _ := getStringProp(appObj, atspiIface+".Name")

		// Get app's windows
		appChildCount, _ := getInt32Prop(appObj, atspiIface+".ChildCount")
		for w := int32(0); w < appChildCount; w++ {
			var winPath dbus.ObjectPath
			var winBus string
			if err := appObj.Call(atspiIface+".GetChildAtIndex", 0, w).Store(&winBus, &winPath); err != nil {
				continue
			}
			winObj := a11yBus.Object(winBus, winPath)
			winName, _ := getStringProp(winObj, atspiIface+".Name")
			role, _ := getStringProp(winObj, atspiIface+".RoleName")

			if strings.Contains(strings.ToLower(role), "frame") ||
				strings.Contains(strings.ToLower(role), "window") {
				wc.App = appName
				wc.Window = winName

				// Traverse children
				wc.Children = p.traverseChildren(a11yBus, winBus, winPath, 0)
				return wc, nil
			}
		}
	}

	return wc, nil
}

// traverseChildren recursively builds the node tree up to depthLimit.
func (p *ATSPIParser) traverseChildren(bus *dbus.Conn, sender string, path dbus.ObjectPath, depth int) []*ATSPINode {
	if depth >= p.depthLimit {
		return nil
	}

	obj := bus.Object(sender, path)
	childCount, err := getInt32Prop(obj, atspiIface+".ChildCount")
	if err != nil || childCount == 0 {
		return nil
	}

	var nodes []*ATSPINode
	for i := int32(0); i < childCount; i++ {
		var childPath dbus.ObjectPath
		var childSender string
		if err := obj.Call(atspiIface+".GetChildAtIndex", 0, i).Store(&childSender, &childPath); err != nil {
			continue
		}

		childObj := bus.Object(childSender, childPath)
		name, _ := getStringProp(childObj, atspiIface+".Name")
		role, _ := getStringProp(childObj, atspiIface+".RoleName")

		node := &ATSPINode{
			Role: role,
			Name: name,
			ID:   string(childPath),
		}

		// Recurse
		node.Children = p.traverseChildren(bus, childSender, childPath, depth+1)
		nodes = append(nodes, node)
	}
	return nodes
}

// --- D-Bus helpers ---

func getStringProp(obj dbus.BusObject, prop string) (string, error) {
	v, err := obj.GetProperty(prop)
	if err != nil {
		return "", err
	}
	s, _ := v.Value().(string)
	return s, nil
}

func getInt32Prop(obj dbus.BusObject, prop string) (int32, error) {
	v, err := obj.GetProperty(prop)
	if err != nil {
		return 0, err
	}
	n, _ := v.Value().(int32)
	return n, nil
}
