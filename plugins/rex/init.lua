-- snippets-view for Rex: the action `snippets` opens snippets-view as a
-- sidebar along the right edge of the window, or goes to / closes the one
-- already open there.
--
-- `snippets-view rex install` copies this file to
-- ~/.config/rex/plugins/snippets/init.lua and loads it from init.lua:
--
--   dofile(".../plugins/snippets/init.lua").setup({
--     bin = { "/Users/you/.local/bin/snippets-view" }, key = "alt+cmd+s" })
--
-- The view gets SNIPPETS_START_PANE=<block it was opened from>: its first
-- target. After that it follows focus itself (`rex events`), so it does not
-- need reopening when you work in another block.

local M = {}

local SHELL = "com.superlogical.terminal.shell"
local TERMINAL = "com.superlogical.terminal"

local function basename(path)
  return (tostring(path):gsub("^.*/", ""))
end

function M.setup(opts)
  opts = opts or {}
  local bin = opts.bin or { (os.getenv("HOME") or "") .. "/.local/bin/snippets-view" }
  if type(bin) == "string" then bin = { bin } end
  local label = opts.label or "snippets"
  local width = opts.width or 0.1 -- the sidebar's share of the window
  local program = basename(bin[1])

  local function blocks(session_id)
    local listed, err = rex.session.list_blocks{ session_id = session_id }
    if listed == nil then error("snippets: list_blocks: " .. tostring(err), 0) end
    return listed.blocks or {}
  end

  -- runs_view: the label alone is not proof; only a block whose program is
  -- snippets-view may be closed or reused.
  local function runs_view(block_id)
    local p = rex.block.call(TERMINAL, "process", { block_id = block_id })
    local fg = p and p.foreground
    return fg ~= nil and (fg.name == program or basename(fg.path or "") == program)
  end

  -- root_of: the ID of the top node of a window's tiled layout, a split or
  -- the only block.
  local function root_of(session_id, window_id)
    local view = rex.session.view{ session_id = session_id }
    for _, w in ipairs(view and view.windows or {}) do
      if w.window_id == window_id then
        for _, l in ipairs(w.layers or {}) do
          local node = l.kind == "tiled" and l.layout or nil
          if node ~= nil then
            return (node.split and node.split.split_id) or node.block_id
          end
        end
      end
    end
  end

  local function find_view(list, window_id)
    for _, b in ipairs(list) do
      if b.label == label and b.window_id == window_id and b.placement == "placed"
        and runs_view(b.block_id) then
        return b
      end
    end
  end

  rex.action{
    name = "snippets",
    title = "Snippets: Toggle View",
    description = "Open snippets-view beside this block, or go to / close the open one.",
    category = "Snippets",
    keywords = "snippet text paste",
    args = { focus = "boolean?" },
    run = function(ctx, args)
      if ctx.server ~= nil then error("snippets: not available on a remote host", 0) end
      local target = ctx.block_id
      if target == nil then
        -- `rex do snippets -s S` from outside Rex has no invoking block: use
        -- the focused block of the session's active window.
        local view = rex.session.view{ session_id = ctx.session_id }
        for _, w in ipairs(view and view.windows or {}) do
          if w.window_id == view.active_window_id then target = w.focused_block_id end
        end
      end
      if target == nil then error("snippets: no focused block", 0) end

      local list = blocks(ctx.session_id)
      local here
      for _, b in ipairs(list) do
        if b.block_id == target then here = b end
      end
      if here == nil or here.window_id == nil or here.placement ~= "placed" then
        error("snippets: the invoking block is not in a window", 0)
      end

      local open = find_view(list, here.window_id)
      if open ~= nil then
        if open.block_id == target then
          local _, err = rex.call("block.close", { session_id = ctx.session_id, block_id = open.block_id })
          if err ~= nil then error("snippets: close: " .. tostring(err), 0) end
          return { closed = open.block_id }
        end
        local _, err = rex.session.focus_block{ block_id = open.block_id }
        if err ~= nil then error("snippets: focus: " .. tostring(err), 0) end
        return { focused = open.block_id, target = target }
      end

      -- Terminal options have no env field, so env(1) sets the variable. The
      -- command runs in the login shell's environment, so the view finds the
      -- rex CLI and anything else on PATH.
      local command = { "/usr/bin/env", "SNIPPETS_START_PANE=" .. target }
      for _, part in ipairs(bin) do command[#command + 1] = part end
      local made, err = rex.session.new_split{
        -- The root of the window's tiled layout: the sidebar runs the full
        -- height of the window, beside every block in it.
        anchor_id = root_of(ctx.session_id, here.window_id) or target,
        direction = "horizontal",
        side = "after",       -- on the right
        ratio = 1 - width,    -- the share of the left part: everything else
        focus = args.focus ~= false, -- straight into the list; focus=false keeps it on the block
        layout = { block = { flavor = SHELL, label = label, options = { command = command } } },
      }
      if err ~= nil then error("snippets: split: " .. tostring(err), 0) end
      return { opened = made, target = target }
    end,
  }

  if opts.key then rex.bind(opts.key, "snippets") end
end

return M
