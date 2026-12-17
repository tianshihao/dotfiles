# ~/.config/fish/config.fish

set -gx LANG C.UTF-8
set -gx LC_CTYPE C.UTF-8

# Keep inherited PATH entries first and avoid changing universal fish_user_paths.
switch (uname -s)
    case Darwin
        fish_add_path --path --append /opt/homebrew/bin /usr/local/bin
    case Linux
        if set -q CUDA_HOME; and test -n "$CUDA_HOME"
            fish_add_path --path --append "$CUDA_HOME/bin"
        else
            fish_add_path --path --append /usr/local/cuda/bin
        end
end

function fish_greeting
   set -l user_color "$(set_color --bold f4ff32)"
   set -l host_color "$(set_color --bold ff70c8)"
   set -l time_color "$(set_color --bold 82cfff)"
   set -l weekday_color "$(set_color --bold 76e6af)"
   set -l normal "$(set_color normal)"
   set -l calendar (LC_ALL=C date '+%F %T%n%A')
   printf 'Welcome back, %s@%s%s!\n' "$user_color" "$USER" "$normal"
   printf 'It is %s%s%s %s(%s)%s and this machine is called %s[%s]%s\n' \
       "$time_color" "$calendar[1]" "$normal" "$weekday_color" "$calendar[2]" "$normal" \
       "$host_color" "$hostname" "$normal"
end

# shell
abbr --add c clear
abbr --add e exit
type -q lazygit; and abbr --add lz lazygit
type -q ranger; and abbr --add r ranger
abbr --add lla ll -a
abbr --add s 'source "$__fish_config_dir/config.fish"'

# git
abbr --add gaa git add .
abbr --add gb git branch
abbr --add gba git branch -a
abbr --add gbd git branch -D
abbr --add gbdr git branch -D -r
abbr --add gca git commit --amend
abbr --add gcf git clean -f
abbr --add gcm git commit -m
abbr --add gcn git clean -n
abbr --add gco git checkout
abbr --add gco. git checkout .
abbr --add gcob git checkout -b
abbr --add gcom git checkout master
abbr --add gcp git cherry-pick
abbr --add gcpa git cherry-pick --abort
abbr --add gcpc git cherry-pick --continue
abbr --add gcz git cz
abbr --add gl git log
abbr --add glo git log --oneline
abbr --add gpl git pull
abbr --add gplr git pull -r
abbr --add gpof git push origin --force
abbr --add gps git push
abbr --add grb git rebase
abbr --add grba git rebase --abort
abbr --add grbc git rebase --continue
abbr --add grbi git rebase -i
abbr --add grbm git rebase master
abbr --add grbs git rebase --skip
abbr --add grh git reset --hard
abbr --add grhh git reset --hard HEAD
abbr --add grhh1 git reset --hard HEAD^
abbr --add grhh10 git reset --hard HEAD^^^^^^^^^
abbr --add grs git reset --soft
abbr --add grsh git reset --soft HEAD
abbr --add grsh1 git reset --soft HEAD^
abbr --add gs git status
abbr --add gst git stash
abbr --add gsta git stash apply
abbr --add gstl git stash list
abbr --add gstp git stash pop
abbr --add gsts git stash save 
abbr --add gsu git submodule update --init --recursive

# Open the current directory in the available desktop file manager.
if type -q nautilus
    abbr --add n. nautilus .
else if type -q explorer.exe
    abbr --add n. explorer.exe .
else if type -q xdg-open
    abbr --add n. xdg-open .
else if test (uname -s) = Darwin; and type -q open
    abbr --add n. open .
end

# yazi
type -q yazi; and abbr --add y yazi

# fish
abbr --add fv fish_vi_key_bindings
abbr --add fn fish_default_key_bindings

# vi 模式光标保持方块
set -g fish_cursor_insert underscore
set -g fish_cursor_replace_one block

# rsync
type -q rsync; and alias rs='rsync -ahzP --partial-dir=.rsync-partial --timeout=120'

if status is-interactive
    fish_vi_key_bindings
end
