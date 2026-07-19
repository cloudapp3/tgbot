package ext

import "sort"

// HandlerHandle identifies a registered handler.
// Remove is safe to call concurrently and more than once.
type HandlerHandle struct {
	app       *Application
	groupID   uint64
	handlerID uint64
}

// Remove unregisters the handler. It reports whether this call removed it.
func (handle *HandlerHandle) Remove() bool {
	if handle == nil || handle.app == nil {
		return false
	}
	return handle.app.removeHandler(handle.groupID, handle.handlerID)
}

// HandlerGroup is an ordered group of handlers with shared filters and middleware.
// At most the first matching handler in a group runs for each update.
type HandlerGroup struct {
	app *Application
	id  uint64
}

type routerState struct {
	globalMiddleware []Middleware
	groups           []*handlerGroupState
	nextGroupID      uint64
	nextHandlerID    uint64
	nextSequence     uint64
}

type handlerGroupState struct {
	id         uint64
	parentID   uint64
	priority   int
	sequence   uint64
	implicit   bool
	filters    []Filter
	middleware []Middleware
	handlers   []registeredHandler
}

type registeredHandler struct {
	id      uint64
	handler Handler
}

type routingSnapshot struct {
	globalMiddleware []Middleware
	groups           []handlerGroupSnapshot
}

type handlerGroupSnapshot struct {
	priority   int
	sequence   uint64
	filters    []Filter
	middleware []Middleware
	handlers   []registeredHandler
}

// Use appends global middleware in execution order.
func (app *Application) Use(middleware ...Middleware) {
	if app == nil {
		return
	}

	middleware = compactMiddleware(middleware)
	if len(middleware) == 0 {
		return
	}

	app.mu.Lock()
	app.router.globalMiddleware = append(app.router.globalMiddleware, middleware...)
	app.mu.Unlock()
}

// Group creates an explicit handler group at the default priority.
// All non-nil filters must match before the group is considered.
func (app *Application) Group(filters ...Filter) *HandlerGroup {
	return app.GroupWithPriority(0, filters...)
}

// GroupWithPriority creates an explicit handler group.
// Lower priorities run first; groups with equal priority keep registration order.
func (app *Application) GroupWithPriority(priority int, filters ...Filter) *HandlerGroup {
	if app == nil {
		return nil
	}

	app.mu.Lock()
	group := app.newGroupLocked(0, priority, false, compactFilters(filters))
	app.mu.Unlock()

	return &HandlerGroup{app: app, id: group.id}
}

// AddHandler appends a handler to the routing chain.
func (app *Application) AddHandler(handler Handler) {
	_ = app.AddHandlerHandle(handler)
}

// AddHandlerHandle appends a handler and returns a removable registration handle.
// Each application-level registration is placed in its own implicit group so all
// matching handlers continue to run in registration order.
func (app *Application) AddHandlerHandle(handler Handler) *HandlerHandle {
	if app == nil || handler == nil {
		return nil
	}

	app.mu.Lock()
	group := app.newGroupLocked(0, 0, true, nil)
	handle := app.addHandlerLocked(group, handler)
	app.mu.Unlock()
	return handle
}

// Use appends middleware shared by every handler in the group.
func (group *HandlerGroup) Use(middleware ...Middleware) {
	if group == nil || group.app == nil {
		return
	}

	middleware = compactMiddleware(middleware)
	if len(middleware) == 0 {
		return
	}

	group.app.mu.Lock()
	if state := group.app.findGroupLocked(group.id); state != nil {
		state.middleware = append(state.middleware, middleware...)
	}
	group.app.mu.Unlock()
}

// Group creates a child group at the default priority.
// Child groups dynamically inherit filters and middleware from every ancestor.
func (group *HandlerGroup) Group(filters ...Filter) *HandlerGroup {
	return group.GroupWithPriority(0, filters...)
}

// GroupWithPriority creates a child group at the provided priority.
// Lower priorities run first; groups with equal priority keep registration order.
func (group *HandlerGroup) GroupWithPriority(priority int, filters ...Filter) *HandlerGroup {
	if group == nil || group.app == nil {
		return nil
	}

	group.app.mu.Lock()
	if group.app.findGroupLocked(group.id) == nil {
		group.app.mu.Unlock()
		return nil
	}
	child := group.app.newGroupLocked(group.id, priority, false, compactFilters(filters))
	group.app.mu.Unlock()
	return &HandlerGroup{app: group.app, id: child.id}
}

// SetPriority changes the group priority and returns the group for chaining.
// Lower priorities run first; equal priorities retain registration order.
func (group *HandlerGroup) SetPriority(priority int) *HandlerGroup {
	if group == nil || group.app == nil {
		return group
	}

	group.app.mu.Lock()
	if state := group.app.findGroupLocked(group.id); state != nil {
		state.priority = priority
	}
	group.app.mu.Unlock()
	return group
}

// AddHandler appends a handler to the group.
func (group *HandlerGroup) AddHandler(handler Handler) *HandlerHandle {
	if group == nil || group.app == nil || handler == nil {
		return nil
	}

	group.app.mu.Lock()
	state := group.app.findGroupLocked(group.id)
	var handle *HandlerHandle
	if state != nil {
		handle = group.app.addHandlerLocked(state, handler)
	}
	group.app.mu.Unlock()
	return handle
}

func (app *Application) newGroupLocked(parentID uint64, priority int, implicit bool, filters []Filter) *handlerGroupState {
	app.router.nextGroupID++
	app.router.nextSequence++
	group := &handlerGroupState{
		id:       app.router.nextGroupID,
		parentID: parentID,
		priority: priority,
		sequence: app.router.nextSequence,
		implicit: implicit,
		filters:  filters,
	}
	app.router.groups = append(app.router.groups, group)
	return group
}

func (app *Application) addHandlerLocked(group *handlerGroupState, handler Handler) *HandlerHandle {
	app.router.nextHandlerID++
	handlerID := app.router.nextHandlerID
	group.handlers = append(group.handlers, registeredHandler{id: handlerID, handler: handler})
	return &HandlerHandle{app: app, groupID: group.id, handlerID: handlerID}
}

func (app *Application) findGroupLocked(groupID uint64) *handlerGroupState {
	for _, group := range app.router.groups {
		if group.id == groupID {
			return group
		}
	}
	return nil
}

func (app *Application) removeHandler(groupID, handlerID uint64) bool {
	if app == nil {
		return false
	}

	app.mu.Lock()
	defer app.mu.Unlock()

	for groupIndex, group := range app.router.groups {
		if group.id != groupID {
			continue
		}
		for handlerIndex, handler := range group.handlers {
			if handler.id != handlerID {
				continue
			}

			copy(group.handlers[handlerIndex:], group.handlers[handlerIndex+1:])
			group.handlers[len(group.handlers)-1] = registeredHandler{}
			group.handlers = group.handlers[:len(group.handlers)-1]
			if group.implicit && len(group.handlers) == 0 {
				copy(app.router.groups[groupIndex:], app.router.groups[groupIndex+1:])
				app.router.groups[len(app.router.groups)-1] = nil
				app.router.groups = app.router.groups[:len(app.router.groups)-1]
			}
			return true
		}
		return false
	}
	return false
}

func (app *Application) snapshotRouting() (routingSnapshot, ErrorHandler, bool) {
	if app == nil {
		return routingSnapshot{}, nil, false
	}

	app.mu.RLock()
	groupsByID := make(map[uint64]*handlerGroupState, len(app.router.groups))
	for _, group := range app.router.groups {
		groupsByID[group.id] = group
	}
	snapshot := routingSnapshot{
		globalMiddleware: append([]Middleware(nil), app.router.globalMiddleware...),
		groups:           make([]handlerGroupSnapshot, 0, len(app.router.groups)),
	}
	for _, group := range app.router.groups {
		filters, middleware := inheritedRouting(group, groupsByID)
		snapshot.groups = append(snapshot.groups, handlerGroupSnapshot{
			priority:   group.priority,
			sequence:   group.sequence,
			filters:    filters,
			middleware: middleware,
			handlers:   append([]registeredHandler(nil), group.handlers...),
		})
	}
	errorHandler := app.errorHandle
	continueOnError := app.continueOnError
	app.mu.RUnlock()

	sort.SliceStable(snapshot.groups, func(i, j int) bool {
		if snapshot.groups[i].priority == snapshot.groups[j].priority {
			return snapshot.groups[i].sequence < snapshot.groups[j].sequence
		}
		return snapshot.groups[i].priority < snapshot.groups[j].priority
	})
	return snapshot, errorHandler, continueOnError
}

func inheritedRouting(group *handlerGroupState, groupsByID map[uint64]*handlerGroupState) ([]Filter, []Middleware) {
	lineage := make([]*handlerGroupState, 0, 4)
	for current := group; current != nil; current = groupsByID[current.parentID] {
		lineage = append(lineage, current)
		if current.parentID == 0 {
			break
		}
	}

	var filters []Filter
	var middleware []Middleware
	for index := len(lineage) - 1; index >= 0; index-- {
		filters = append(filters, lineage[index].filters...)
		middleware = append(middleware, lineage[index].middleware...)
	}
	return filters, middleware
}

func (group handlerGroupSnapshot) matches(ctx *Context) bool {
	for _, filter := range group.filters {
		if filter != nil && !filter.Match(ctx) {
			return false
		}
	}
	return true
}

func wrapHandler(handler HandlerFunc, middleware []Middleware) HandlerFunc {
	for index := len(middleware) - 1; index >= 0; index-- {
		if handler == nil {
			return nil
		}
		if middleware[index] != nil {
			handler = middleware[index](handler)
		}
	}
	return handler
}

func compactFilters(filters []Filter) []Filter {
	compacted := make([]Filter, 0, len(filters))
	for _, filter := range filters {
		if filter != nil {
			compacted = append(compacted, filter)
		}
	}
	return compacted
}

func compactMiddleware(middleware []Middleware) []Middleware {
	compacted := make([]Middleware, 0, len(middleware))
	for _, item := range middleware {
		if item != nil {
			compacted = append(compacted, item)
		}
	}
	return compacted
}
