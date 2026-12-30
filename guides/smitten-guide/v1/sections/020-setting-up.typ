== Setting up your computer <setting-up>

Install smitten first: see "Installing smitten" in the README. It needs Pandoc and Typst. The rest is optional: any editor works, and this sets up VS Code to write a doc and see the finished file in one window.

+ *Install Pandoc and Typst.* `smitten install deps` says whether you have them and how to get them on your system.

+ *Install VS Code* from https://code.visualstudio.com.

+ *Turn on the `code` command.* On a Mac, press Cmd+Shift+P in VS Code, type `shell command` and pick the line that installs `code`. On Windows, keep "Add to PATH" checked in the installer. On Linux the package does it. Open a new terminal and check with `code --version`.

+ *Get an AI agent.* Pick one. Each works inside VS Code or in a terminal. Each needs an account with the company that makes it, and may need a paid plan.

  #table(
    columns: 3,
    table.header([agent], [in VS Code], [in a terminal]),
    [GitHub Copilot], [built in: sign in with GitHub], [`npm install -g @github/copilot`, then `copilot`],
    [Claude Code], [`code --install-extension anthropic.claude-code`], [https://claude.com/claude-code, then `claude`],
  )

  The `npm` command comes with Node.js, from https://nodejs.org. Copilot needs version 22 or newer.

  Any other agent works if it reads a rules file and can run commands.

  Then run `smitten install agent claude <your documents folder>`. It writes smitten's rules to `CLAUDE.md`. If your agent reads `AGENTS.md`, copy the block there, from the `smitten:begin` line to the `smitten:end` line.

+ *Add extensions,* any you find useful. Search for the name in the Extensions view, or run `code --install-extension <name>`.

  #table(
    columns: 2,
    table.header([extension], [for]),
    [`battlecook.omni-viewer`], [looking at PDF, Word, Excel, PowerPoint and EPUB files],
    [`PrasertKana.powerpoint-viewer-sidekick`], [looking at PowerPoint only],
    [`asciidoctor.asciidoctor-vscode`], [AsciiDoc, with a preview],
  )

  For colors in `.typ` files, search for Typst. Such an extension may mark `#pic` and other words smitten adds as errors. Go by `smitten vet <doc>` instead.

+ *Install LibreOffice* if you want to edit Word, PowerPoint or Excel files. Its command is `soffice`.

  - Mac: `brew install --cask libreoffice` if you have Homebrew, or the download page below
  - Windows: `winget install -e --id TheDocumentFoundation.LibreOffice`
  - Linux: your package manager, or https://www.libreoffice.org/download

  Check with `soffice --version`. If it is not found, add its folder to your PATH: `/Applications/LibreOffice.app/Contents/MacOS` on a Mac, `C:\Program Files\LibreOffice\program` on Windows.

+ *Choose what opens your files.* `smitten open <doc>` or `smitten open --file <path>` opens one, in VS Code when it is there. `smitten open list` shows other commands, and `smitten config set openCmdDefault "<command>"` saves the one you want.
