package ai

import (
	"cmp"
	"slices"
	"strings"
)

// nodeTypes are the types a behavior tree's node can have, with the most
// children one of Treyarch's has where that is a limit.
var nodeTypes = map[string]int{
	"action": 0, "condition_script": 0, "condition_script_negate": 0, "condition_service_script": 0,
	"link_node": 0, "behavior_state_machine": 0,
	"decorator_random": 1, "decorator_timer": 1,
	"parallel": many, "sequence": many, "selector": many, "probability_selector": many, "condition_blackboard": many, "decorator_script": many,
}

const many = 1 << 30

// attributes are those the linker knows a node by, in lower case: it doesn't
// mind the case.
var attributes = []string{"id", "type", "children", "actionname", "asmstatename", "actionnotify", "startfunction", "updatefunction", "terminatefunction",
	"loopingaction", "actiontimemax", "scriptfunction", "interruptname", "cooldownmin", "cooldownmax", "percentchance", "filename"}

// node looks at one node of a behavior tree.
func (c *checker) node(path string, o *object) {
	typ, id := strings.ToLower(cmp.Or(o.text("type"), "action")), o.text("id") // the linker takes one with no type for an action
	most, known := nodeTypes[typ]
	for _, k := range o.keys {
		if !slices.Contains(attributes, strings.ToLower(k)) {
			c.add(Warning, path, o.at(k), "the node %q has the attribute %q, which the linker doesn't know", id, k)
		}
	}
	if s := o.text("ASMStateName"); s != "" && c.subs != nil && !c.subs[strings.ToLower(s)] {
		c.add(Error, path, o.at("ASMStateName"), "the node %q plays %q, which is no substate@state of the .ai_asm", id, s)
	}
	switch {
	case typ == "action":
		if o.get("ActionName") == nil {
			c.add(Error, path, o.line, "the action %q has no ActionName", id)
		}
	case typ == "condition_script" || typ == "condition_script_negate":
		if o.text("scriptFunction") == "" && o.text("interruptName") == "" {
			c.add(Error, path, o.line, "the %s %q has neither scriptFunction nor interruptName", typ, id)
		}
	case !known:
		c.add(Note, path, o.at("type"), "the node %q has the type %q, which isn't a known one", id, typ)
		return
	}
	if kids, _ := o.get("children").([]any); len(kids) > most {
		c.add(Note, path, o.at("children"), "the %s %q has %s, and no stock one more than %d", typ, id, count(len(kids), "child", "children"), most)
	}
}
