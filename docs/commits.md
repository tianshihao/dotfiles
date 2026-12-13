# Commitizen

Commitizen helps you write git commit messages in a standard way. This is good for teams or making changelogs.

### How to set up

#### 1. If Node.js and npm are not installed

First, install Node.js and npm:

```bash
sudo apt update
sudo apt install -y nodejs npm
```

#### 2. If Node.js and npm are already installed

Recommended: Install Commitizen globally so you can use `git cz` anywhere:

```bash
npm install -g commitizen
commitizen init cz-emoji-conventional --save-dev --save-exact --force
```

Or, if you prefer local install (use `npx cz`):

```bash
npm install --save-dev commitizen
npx commitizen init cz-emoji-conventional --save-dev --save-exact --force
```

#### 3. How to use on a new machine

1. Clone the dotfiles repo.
2. Run:
   ```bash
   npm install
   ```
3. Use Commitizen to commit:
  ```bash
  git cz
  ```
  or (if not installed globally)
  ```bash
  npx cz
  ```

---

## Changelog with Emoji Commits

If you use cz-emoji-conventional (emoji commit style), use the following method to generate a changelog that recognizes emoji commits:

1. Install the tools (globally or with npx):
   ```bash
   npm install -g conventional-changelog-cli conventional-changelog-emoji
   # or just use npx without global install
   # npx conventional-changelog -p emoji -i CHANGELOG.md -s
   ```
2. Generate or update your changelog:
   ```bash
   npx conventional-changelog -p emoji -i CHANGELOG.md -s -r 0
   ```

This will parse your cz-emoji-conventional commit messages and generate a changelog with emoji support.

If your changelog is empty, make sure your commit messages follow the emoji conventional format (e.g. `✨ feat: ...`).
