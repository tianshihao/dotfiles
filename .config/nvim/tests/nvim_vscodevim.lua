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
  function() eq(false,mc.hasCursors(),"second Escape clears extra cursor") end,
  function() buffer({"alpha","bravo","charlie"},0); vim.api.nvim_win_set_cursor(0,{2,0}); vim.cmd.AddCursorAbove() end,
  function() eq(true,mc.hasCursors(),"Add Cursor Above command") end,
  "<Esc>",
  function() vim.api.nvim_win_set_cursor(0,{1,0}); vim.cmd.AddCursorBelow() end,
  function() eq(true,mc.hasCursors(),"Add Cursor Below command") end,
  "yiw",
  "$p",
  function() eq({"alphaalpha","bravobravo","charlie"},lines(),"each cursor pastes its own yank") end,
  "<Esc>",
  function() buffer({"blah (foo [bar 'baz'])"},17) end,
  "vaf",
  function() eq("'baz'",visual(),"af selects innermost quoted text") end,
  "af",
  function() eq("[bar 'baz']",visual(),"af expands to brackets") end,
  "af",
  function() eq("(foo [bar 'baz'])",visual(),"af expands to parentheses") end,
  "<Esc>",
  function() buffer({"hello"},1) end,
  "ysiw]",
  function() eq({"[hello]"},lines(),"Normal add surround with a motion"); buffer({"hello"},1) end,
  "viwS)",
  function() eq({"(hello)"},lines(),"Visual surround") end,
  "cs)]",
  function() eq({"[hello]"},lines(),"Normal change surround") end,
  "ds]",
  function() eq({"hello"},lines(),"Normal delete surround"); buffer({"int x = (foo());"},10); vim.bo.filetype="c"; vim.bo.commentstring="/* %s */" end,
  "gCiw",
  function() eq({"int x = (/* foo */());"},lines(),"gC motion comments range"); buffer({"a = 1"},0);vim.bo.filetype="python";vim.bo.commentstring="# %s" end,
  "gcc",
  function() eq({"# a = 1"},lines(),"gcc line comment"); eq("<Plug>Sneak_s",vim.fn.maparg("s","n"),"keeps Normal Sneak"); eq("",vim.fn.maparg("s","x"),"Visual s is native") end,
  function() buffer({'<b class="x">word</b>'},14) end,
  "csttstrong<CR>",
  function() eq({'<strong class="x">word</strong>'},lines(),"tag change with Enter keeps attributes"); vim.api.nvim_win_set_cursor(0,{1,19}) end,
  "cst<lt>em>",
  function() eq({"<em>word</em>"},lines(),"tag change with > drops old attributes"); vim.api.nvim_win_set_cursor(0,{1,4}) end,
  "dst",
  function() eq({"word"},lines(),"delete tag surround"); buffer({'"test"'},2) end,
  "cs<Char-34>t123>",
  function() eq({"<123>test</123>"},lines(),"README quote-to-tag example"); buffer({"token"},1) end,
  "viwS<lt>em>",
  function() eq({"<em>token</em>"},lines(),"Visual angle key opens tag entry") end,
  function() buffer({"// one two three four five six seven eight"},4); vim.bo.comments="://"; vim.bo.commentstring="// %s"; vim.bo.textwidth=20; vim.bo.formatoptions="tcq" end,
  "Vgq",
  function()
    eq(true,#lines()>1,"Visual gq wraps text")
    for _, line in ipairs(lines()) do eq("// ",line:sub(1,3),"gq preserves comment prefix") end
  end,
  function() buffer({"alpha beta"},7); vim.fn.setreg("a","omega") end,
  '"a<Space>Riw',
  function() eq({"alpha omega"},lines(),"leader R motion replaces from named register") end,
  function() eq("<Plug>Sneak_s",vim.fn.maparg("z","o"),"operator-pending Sneak z") end,
  function() eq("vim.lsp.buf.implementation()",vim.fn.maparg("gri","n",false,true).desc,"native gri remains mapped"); eq("",vim.fn.maparg(vim.g.mapleader.."lr","n"),"extra leader lr is gone") end,
  function()
    local called = {}

    for _, target in ipairs({ "declaration", "definition", "references" }) do
      vim.lsp.buf[target] = function() called[#called + 1] = target end
    end
    vim.lsp.buf.hover = function() called[#called + 1] = "hover" end
    _G.compat_navigation = called
  end,
  function() vim.o.timeoutlen = 40 end,
  "gd", "gi", "gr", "gh",
  function()
    eq({ "declaration", "definition", "references", "hover" }, _G.compat_navigation, "gd/gi/gr navigation and gh hover")
  end,
  function() buffer({"register"},0); vim.fn.setreg("a","") end,
  "viw<C-l>ay",
  function()
    eq("register",vim.fn.getreg("a"),"Visual Ctrl-L is a register prefix")
    eq("",vim.fn.maparg("<C-r>","n"),"Normal Ctrl-R keeps native redo")
    eq("",vim.fn.maparg("<C-r>","x"),"Visual Ctrl-R no longer remapped")
    eq("<Esc>O",vim.fn.maparg("<C-k>","i"),"Insert Ctrl-K still inserts a line above")
    eq("",vim.fn.maparg("<C-k>","n"),"Normal Ctrl-K is no longer mapped")
    eq("",vim.fn.maparg("<C-k>","x"),"Visual Ctrl-K is no longer mapped")
    eq("",vim.fn.maparg(vim.g.mapleader.."r","x"),"Visual leader r alias removed")
    buffer({"normal register"},0); vim.fn.setreg("a","")
  end,
  "<C-l>ayiw",
  function() eq("normal",vim.fn.getreg("a"),"Normal Ctrl-L is a register prefix") end,
  function()
    buffer(vim.tbl_map(tostring, vim.fn.range(1,100)),0)
    vim.wo.scroll = 5
    eq("",vim.fn.maparg("<C-d>","n"),"Normal Ctrl-D is native")
    eq("",vim.fn.maparg("<C-d>","x"),"Visual Ctrl-D is native")
    eq("-",vim.fn.maparg("<C-d>","i"),"Insert Ctrl-D is unchanged")
  end,
  "<C-d>",
  function()
    eq(6,vim.fn.line("."),"Normal Ctrl-D scrolls down")
    eq(false,mc.hasCursors(),"Ctrl-D does not add cursors")
  end,
  "v<C-d>",
  function()
    eq(11,vim.fn.line("."),"Visual Ctrl-D scrolls down")
    eq("v",vim.fn.mode(),"Visual Ctrl-D stays in Visual mode")
  end,
  "<Esc>",
  function() buffer({"call(alpha, beta, gamma)"},13) end,
  "viacX<Esc>",
  function() eq({"call(alpha, X, gamma)"},lines(),"inner argument object"); buffer({"call(alpha, beta, gamma)"},13) end,
  "daa",
  function() eq({"call(alpha, gamma)"},lines(),"around argument removes adjacent separator"); buffer({"","alpha","beta",""},0) end,
  "die",
  function() eq({"",""},lines(),"inner entire-buffer object"); buffer({"if x:","  foo()","  bar()","next()"},0); vim.api.nvim_win_set_cursor(0,{2,2}) end,
  "dii",
  function() eq({"if x:","next()"},lines(),"inner indentation object"); buffer({"if x:","  foo()","  bar()","next()","tail()"},0); vim.api.nvim_win_set_cursor(0,{2,2}) end,
  "dai",
  function() eq({"next()","tail()"},lines(),"around indentation includes previous line"); buffer({"if x:","  foo()","  bar()","next()","tail()"},0); vim.api.nvim_win_set_cursor(0,{2,2}) end,
  "daI",
  function() eq({"tail()"},lines(),"around indentation with both boundaries"); buffer({"fooBar"},0) end,
  "<Space>mw",
  function()
    for _, suffix in ipairs({"s","f","F","t","T","w","b","l","h","e","ge","j","k","/"," bdt"," bdw"," bde"," bdjk"," j","2s","2f","2F","2t","2T"," bd2t"}) do
      eq(true, vim.fn.maparg("  " .. suffix,"n") ~= "", "README EasyMotion entry: " .. suffix)
    end
  end,
  function() if #vim.api.nvim_get_runtime_file("lua/cjk-motion/camel.lua", false) > 0 then eq(4,vim.fn.col("."),"CamelCase subword motion") else print("SKIP CamelCase: local CJK plugin has no CamelCase module") end; eq(true,vim.fn.maparg("  s","n")~="","EasyMotion search mapping") end,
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
