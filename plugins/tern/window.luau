--!strict
-- snippets-view for Tern (window half). The command "Snippets" (action
-- plugin.snippets-view.toggle) opens snippets-view as a sidebar along the
-- right edge of the tab, goes to it when it is already open there, and closes
-- it when run from the view itself.
--
-- The view gets SNIPPETS_START_PANE=<block it was opened from>: its first
-- target. After that it follows focus itself (`tern events`), so it does not
-- need reopening when you work in another block.

-- `snippets-view tern install` writes the binary's path in place of @BIN@.
local BIN = "@BIN@"
if string.sub(BIN, 1, 1) == "@" then
	BIN = (tern.getenv("HOME") or "") .. "/.local/bin/snippets-view"
end
local SHARE = 0.10 -- the sidebar's share of the tab's width
local MIN_COLS = 12
local TERN = tern.getenv("TERN_EXE") or "/Applications/Tern.app/Contents/MacOS/tern"

-- tab id -> the view opened there. Window memory: a plugin reload forgets it,
-- and the view left open then has to be closed by hand.
local views: { [number]: number } = {}

local function id(n: number): string
	return string.format("%.0f", n) -- pane ids pass 2^31; keep them decimal
end

local function shq(s: string): string
	return "'" .. (string.gsub(s, "'", "'\\''")) .. "'"
end

local function is_terminal(cx: WindowCx, pane: number): boolean
	local p = cx.session:pane(pane)
	return p ~= nil and (p.kind == nil or p.kind == "terminal" or p.kind == "agent")
end

local function live_view(cx: WindowCx, tab: number): number?
	local v = views[tab]
	if v and cx.session:pane(v) and cx.session:tab_of(v) == tab then
		return v
	end
	views[tab] = nil :: any
	return nil
end

-- right_edge is the pane to split for a sidebar: follow the right side of
-- every left|right split from the root. Tern splits panes, not the tree, so
-- when that ends in a stacked column the sidebar is as tall as its top pane;
-- otherwise it runs the tab's full height.
local function right_edge(root: TabTree): number?
	local t = root
	while true do
		if t.pane then
			return t.pane
		end
		local next = if t.split == "right" then t[2] elseif t.split == "down" then t[1] else nil
		if not next then
			return nil
		end
		t = next
	end
end

-- width is a tree's width in columns: side by side add up (plus the divider),
-- stacked take the wider.
local function width(t: TabTree, cols: { [string]: number }): number
	if t.pane then
		return cols[id(t.pane)] or 0
	end
	local a, b = t[1], t[2]
	if not a or not b then
		return 0
	end
	if t.split == "right" then
		return width(a, cols) + width(b, cols) + 1
	end
	return math.max(width(a, cols), width(b, cols))
end

-- A shell split takes no ratio, so once `tern inspect` reports the column
-- counts, resize the sidebar to SHARE of the tab.
local function size_view(cx: WindowCx, tab: number, pane: number)
	tern.process.run({ TERN, "inspect", "--json", "--window", cx:window_key() }, {}, function(res: ProcessResult, cx2: WindowCx?)
		if res.status ~= 0 or not cx2 or cx2.session:tab_of(pane) ~= tab then
			return
		end
		local ok, data = pcall(tern.json.decode, res.stdout)
		local l = cx2.session:layout(tab)
		if not ok or type(data) ~= "table" or not l then
			return
		end
		local cols: { [string]: number } = {}
		for _, s in data.sessions or {} do
			for _, t in s.tabs or {} do
				for _, b in t.blocks or {} do
					cols[id(b.id)] = b.cols
				end
			end
		end
		local have, total = cols[id(pane)], width(l.root, cols)
		if not have or have <= 0 or total <= 0 then
			return
		end
		local want = math.max(MIN_COLS, math.floor(total * SHARE))
		if want ~= have then
			cx2.layout:resize(pane, "left", want - have)
		end
	end)
end

local function open_view(cx: WindowCx, tab: number, target: number)
	local l = cx.session:layout(tab)
	local edge = l and right_edge(l.root) or target
	local info = cx.session:pane(target)
	-- The title names the block "snippets"; env(1) passes the start target.
	local line = "printf '\\033]0;snippets\\007'; exec /usr/bin/env SNIPPETS_START_PANE="
		.. id(target)
		.. " "
		.. shq(BIN)
	local launch: Launch = { cwd = info and info.cwd or nil, command = line }
	local pane = cx.layout:split(edge, "right", launch, { focus = true })
	if not pane then
		cx:toast("error", "Snippets: could not open the sidebar")
		return
	end
	views[tab] = pane
	size_view(cx, tab, pane)
end

local function toggle(cx: WindowCx)
	local focused = cx.session:focused()
	local tab = focused and cx.session:tab_of(focused)
	if not focused or not tab then
		return
	end
	local v = live_view(cx, tab)
	if v and focused == v then
		views[tab] = nil :: any
		cx.layout:close(v)
	elseif v then
		cx.layout:focus(v)
	elseif not is_terminal(cx, focused) then
		cx:toast("info", "Snippets: focus a terminal block first")
	else
		open_view(cx, tab, focused)
	end
end

tern.command({ id = "toggle", title = "Snippets", keys = { "ctrl+alt+s" }, run = toggle })
