local vscode = require("vscode")
local nx = { "n", "x" }
local save = "workbench.action.files.save"

local function bind(mode, key, command)
  vim.keymap.set(mode, key, function()
    vscode.action(command)
  end, { desc = command })
end

-- Keep a single-leader route for EasyMotion.
vim.keymap.set({ "n", "x", "o" }, "<leader>ms", "<leader><leader>s", { remap = true, desc = "EasyMotion search" })

bind(nx, "<leader>s", "workbench.action.quickTextSearch")
bind(nx, "<leader>a", "editor.action.quickFix")
bind("n", "<leader>rc", "workbench.action.openSettingsJson")
bind(nx, "x", "workbench.action.closeActiveEditor")
bind(nx, "X", "workbench.action.reopenClosedEditor")
bind(nx, "J", "workbench.action.previousEditor")
bind(nx, "K", "workbench.action.nextEditor")
bind(nx, "H", "workbench.action.navigateBack")
bind(nx, "L", "workbench.action.navigateForward")

bind("n", "<leader>w", save)
bind("n", "<leader>ws", "workbench.action.openWorkspaceSettingsFile")
bind("n", "<leader>n", "workbench.action.files.newUntitledFile")
bind("n", "<leader>z", "workbench.action.toggleZenMode")
bind("n", "<C-o>", "workbench.action.files.openFile")
bind("n", "gl", "editor.action.openLink")
bind("n", "gh", "editor.action.showHover")
bind("n", "gd", "editor.action.revealDefinition")
bind("n", "gD", "editor.action.revealDeclaration")
bind("n", "gi", "editor.action.goToImplementation")
bind("n", "<leader>lr", "editor.action.goToReferences")
bind("n", "gr", "editor.action.goToReferences")
bind("n", "<leader>rn", "editor.action.rename")
bind("n", "<leader>p", "editor.action.marker.nextInFiles")
bind("n", "<leader>b", "editor.debug.action.conditionalBreakpoint")
bind("n", "<leader>d", "editor.debug.action.goToNextBreakpoint")
bind("n", ">", "editor.action.indentLines")
bind("n", "<", "editor.action.outdentLines")
bind("x", "<C-i>", "inlineChat.start")

bind("n", "<leader>;", "workbench.action.editor.nextChange")
bind("n", "<leader>,", "workbench.action.editor.previousChange")
bind("n", "<leader>c", "merge-conflict.next")
bind("n", "<leader>cg", "gitlens.showGraphPage")
bind("n", "gs", "git.stage")
bind("n", "<leader>gs", "git.stageAll")
bind("x", "gr", "git.revertSelectedRanges")
bind("x", "gs", "git.stageSelectedRanges")

local function format_and_save(mode, key, command)
  vim.keymap.set(mode, key, function()
    vscode.call(save)
    vscode.call(command)
    vscode.action(save)
  end, { desc = "Save, format and save" })
end

bind("n", "<C-k>", "editor.action.formatDocument")
format_and_save("n", "<C-k><C-k>", "editor.action.formatDocument")
format_and_save("x", "<leader>f", "editor.action.formatSelection")
