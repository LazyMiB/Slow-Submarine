local M = {}
M.__index = M

function M.input(id, action_id, action, handler)
	local node = gui.get_node(id .. "/button")
	if gui.pick_node(node, action.x, action.y) then
		if action_id == hash("mouse_btn_left") then
			if action.pressed then
				handler(true)
			elseif action.released then
				handler(false)
			end
		end
	end
end

function M:self_input(id, action_id, action, handler)
	local decorator = function(pressed)
		if pressed then
			self:toggle()
		end
		handler(pressed)
	end
	M.input(id, action_id, action, decorator)
end

function M:toggle()
	if not self.is_checkbox then return end
	self.state = not self.state
	self:update()
end

function M:is_checked()
	return self.state
end

function M:set_state(state)
	self.state = state
	self:update()
end

function M:update()
	local node = gui.get_node(self.id .. "/button")
	if self.state then
		gui.play_flipbook(node, hash("check-on"))
	else
		gui.play_flipbook(node, hash("check-off"))
	end
end

function M:new(id, is_checkbox, state)
	local instance = {}
	setmetatable(instance, self)
	instance.is_checkbox = is_checkbox
	instance.state = state
	instance.id = id
	return instance
end

return M