-- rex-github: the pull requests and issues of the focused pane's repository,
-- with the pane whose agent works on each branch, in a pane on the right.
-- Review comments, failing checks, conflicts and issues go to an agent with
-- one key; an agent reviews pull requests; merges and cleanups are a key away.

local plugin = rexd.plugin
local opts = plugin.options or {}
local BIN = plugin.dir .. "/bin/rexgithub"
local TERMINAL = "com.superlogical.terminal"
local SHELL = "com.superlogical.terminal.shell"

local function run(argv)
  local r, err = rex.exec(argv)
  if not r then
    error("rex-github: " .. err)
  end
  if not r.ok then
    error("rex-github: " .. (r.stderr ~= "" and r.stderr or "failed"))
  end
  return r.stdout
end

-- The part of the window's width that cols columns take, measured from block.
local function width_share(layout, block, cols)
  local function find(n)
    if n.block_id == block then
      return n
    end
    if n.split then
      return find(n.split.before) or find(n.split.after)
    end
  end
  local node = find(layout)
  local size = rex.block.call(TERMINAL, "size", { block_id = block })
  -- Without an owner, no window shows the pane and its size is not real.
  if not (node and size and size.owner and size.columns > 0 and node.rect[3] > 0) then
    return 0.5
  end
  return math.min(0.5, cols / (size.columns / node.rect[3]))
end

-- A pane cols wide across the whole height of the window, on the right,
-- labeled label. The key focuses the pane, and closes it when it has the focus.
local function side_pane(ctx, label, cols, command)
  local view = rex.session.view{ session_id = ctx.session_id }
  for _, w in ipairs(view and view.windows or {}) do
    local tiled, here, pane
    for _, layer in ipairs(w.layers) do
      if layer.kind == "tiled" then
        tiled = layer
      end
      for _, b in ipairs(layer.blocks) do
        if b.block_id == ctx.block_id then
          here = true
        end
        if b.label == label and layer.kind == "tiled" then
          pane = b.block_id
        end
      end
    end
    if here and tiled then
      if pane == ctx.block_id then
        return rex.call("block.close", { session_id = ctx.session_id, block_id = pane })
      elseif pane then
        return rex.session.focus_block{ session_id = ctx.session_id, block_id = pane }
      end
      -- The pane opens at its width, and the app neither evens out the panes
      -- nor animates it for the next second.
      local share = width_share(tiled.layout, ctx.block_id, cols)
      run{ BIN, "pause" }
      local root = tiled.layout
      return rex.session.new_split{
        anchor_id = root.block_id or root.split.split_id,
        direction = "horizontal",
        side = "after",
        ratio = 1 - share,
        focus = true,
        layout = rex.layout.block{ flavor = SHELL, label = label, options = { command = command, shell = "none" } },
      }
    end
  end
end

rex.action{
  name = "rexgithub_inbox",
  title = "GitHub: Toggle Pull Requests and Issues",
  description = "Show the focused pane's repository: its pull requests and issues, with the agent that works on each. Send reviews, failing checks and issues to agents, review, merge and clean up.",
  category = "rex-github",
  keywords = "github pull requests pr issues review comments checks ci actions failing inbox octo gh diff agent feedback merge worktree",
  run = function(ctx)
    -- The inbox shows the repository of the pane the key was pressed in,
    -- also when it is open already.
    rex.exec{ BIN, "scope", ctx.block_id }
    return side_pane(ctx, "github", 72, { BIN })
  end,
}

-- With a leader, as in `rexd set tornikegomareli.rex-github leader=ctrl+p`,
-- the key is the leader and then o.
rex.bind(opts.leader and (opts.leader .. ">" .. "o") or "ctrl+alt+shift+o", "rexgithub_inbox")
