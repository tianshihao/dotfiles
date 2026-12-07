local function buffer(lines,col)
  vim.cmd.enew({bang=true})
  vim.api.nvim_buf_set_lines(0,0,-1,false,lines)
  vim.api.nvim_win_set_cursor(0,{1,col or 0})
end
local function eq(want,got,case)
  if not vim.deep_equal(want,got) then error(case..": expected "..vim.inspect(want)..", got "..vim.inspect(got)) end
  print("PASS "..case)
end
local function lines() return vim.api.nvim_buf_get_lines(0,0,-1,false) end
local function visual()
  local a,b=vim.fn.getpos("v")[3],vim.fn.col(".")
  if a>b then a,b=b,a end
  return vim.fn.getline("."):sub(a,b)
end

local mc=require("multicursor-nvim")
local steps={
  function() buffer({"foo foo","foo far"},1) end,
  "gb",
  function() eq("v",vim.fn.mode(),"gb selects current word");eq("foo",visual(),"gb word") end,
  "gb",
  function() eq(true,mc.hasCursors(),"gb adds next cursor") end,
  "gb",
  "cbar<Esc>",
  function() eq({"bar bar","bar far"},lines(),"repeat gb and change all occurrences") end,
  "<Esc>",
  function() eq(false,mc.hasCursors(),"Escape clears cursors"); buffer({"foo foo"},0) end,
  "viw",
  "gb",
  "<Esc>",
  function() eq("n",vim.fn.mode(),"Escape exits Visual"); eq(true,mc.hasCursors(),"first Escape leaves multiple cursors") end,
  "<Esc>",
  function() eq(false,mc.hasCursors(),"second Escape clears extra cursor"); buffer({"foo","foo","foo"},1) end,
  "<C-M-Down>",
  function() eq(true,mc.hasCursors(),"add cursor below") end,
  "<Esc>",
  function() buffer({"blah (foo [bar 'baz'])"},17) end,
  "vaf",
  function() eq("'baz'",visual(),"af selects smallest delimited block") end,
  "af",
  function() eq("[bar 'baz']",visual(),"repeated af expands selection") end,
  "af",
  function() eq("(foo [bar 'baz'])",visual(),"af expands again") end,
  "<Esc>",
  function() buffer({"hello"},1) end,
  "viwS)",
  function() eq({"(hello)"},lines(),"Visual surround") end,
  "cs)]",
  function() eq({"[hello]"},lines(),"Normal change surround") end,
  "ds]",
  function() eq({"hello"},lines(),"Normal delete surround"); buffer({"int x = (foo());"},10); vim.bo.filetype="c"; vim.bo.commentstring="/* %s */" end,
  "gCiw",
  function() eq({"int x = (/* foo */());"},lines(),"gC motion comments range"); buffer({"a = 1"},0);vim.bo.filetype="python";vim.bo.commentstring="# %s" end,
  "gcc",
  function() eq({"# a = 1"},lines(),"gcc line comment"); eq("<Plug>Sneak_s",vim.fn.maparg("s","n"),"keeps Normal Sneak"); eq("",vim.fn.maparg("s","x"),"Visual s is native"); eq("Show hover information",vim.fn.maparg("gh","n",false,true).desc,"gh is mapped to LSP hover") end,
  function() buffer({"a.b QQ aXb QQ a.b"},0) end,
  "v2l*",
  function() eq(15,vim.fn.col("."),"Visual star searches literal selection"); eq("n",vim.fn.mode(),"Visual star returns Normal") end,
  function() buffer({"alpha beta"},7); vim.fn.setreg("a","omega") end,
  '"a<Space>Riw',
  function() eq({"alpha omega"},lines(),"leader R motion replaces from named register") end,
  function() eq("<Plug>Sneak_s",vim.fn.maparg("z","o"),"operator-pending Sneak z") end,
  function() eq("",vim.fn.maparg("gri","n"),"gr is not shadowed by a longer mapping"); eq("Show references",vim.fn.maparg(vim.g.mapleader.."lr","n",false,true).desc,"references remains accessible") end,
  function()
    local called = {}
    vim.lsp.get_clients = function() return { {} } end
    for _, target in ipairs({ "definition", "implementation", "references" }) do
      vim.lsp.buf[target] = function() called[#called + 1] = target end
    end
    _G.compat_navigation = called
  end,
  "gd", "gi", "gr",
  function()
    eq({ "definition", "implementation", "references" }, _G.compat_navigation, "gd/gi/gr navigation")
  end,
  function() buffer({"register"},0); vim.fn.setreg("c","") end,
  "viw<Space>rcy",
  function()
    eq("register",vim.fn.getreg("c"),"Visual leader r is a register prefix (including c)")
    eq("Reopen last closed file",vim.fn.maparg("X","n",false,true).desc,"Normal config remains loaded")
    eq("Reload config",vim.fn.maparg(vim.g.mapleader.."vl","n",false,true).desc,"Normal leader vl reloads config")
    for _, mode in ipairs({ "n", "x" }) do
      eq('"',vim.fn.maparg(vim.g.mapleader.."r",mode),"leader r is the register prefix in "..mode)
      for _, mapping in ipairs(vim.api.nvim_get_keymap(mode)) do
        local lhs = mapping.lhs:gsub("<Space>", " ")
        assert(not lhs:match("^ r."), "unexpected leader-r mapping " .. mapping.lhs)
      end
    end
  end,
  function() buffer({"normal register"},0); vim.fn.setreg("c","") end,
  "<Space>rcyiw",
  function()
    eq("normal",vim.fn.getreg("c"),"Normal leader r works with register c and a motion")
  end,
  function() buffer({"foo foo"},1) end,
  "<C-d>",
  "<C-d>",
  function() eq(true,mc.hasCursors(),"Ctrl-D adds matching cursor") end,
  "<Esc>",
  "<Esc>",
  function() buffer({"call(alpha, beta, gamma)"},13) end,
  "viacX<Esc>",
  function() eq({"call(alpha, X, gamma)"},lines(),"inner argument object"); buffer({"","alpha","beta",""},0) end,
  "die",
  function() eq({"",""},lines(),"inner entire-buffer object"); buffer({"if x:","  foo()","  bar()","next()"},0); vim.api.nvim_win_set_cursor(0,{2,2}) end,
  "dii",
  function() eq({"if x:","next()"},lines(),"inner indentation object"); buffer({"fooBar"},0) end,
  "<Space>mw",
  function() eq(4,vim.fn.col("."),"CamelCase subword motion"); eq(true,vim.fn.maparg("  s","n")~="","EasyMotion search mapping") end,
}
local i=0
local function step()
 i=i+1
 local op=steps[i]
 if not op then vim.cmd("qa!"); return end
 local ok,err=xpcall(function() if type(op)=="string" then vim.api.nvim_input(op) else op() end end,debug.traceback)
 if not ok then vim.api.nvim_err_writeln(err); vim.cmd("cquit"); return end
 vim.defer_fn(step,85)
end
vim.defer_fn(step,100)
