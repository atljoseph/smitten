# First run and set-up

This is the first guide a new person meets. Talk in plain words. Say "your documents folder", not "workspace". Never say JSON, markup or exit code unless asked.

1. **Find smitten.** Run `smitten --version`. It prints three lines (smitten with its build time and system, then pandoc, then typst) and always exits 0. In the pilot the developer has put smitten on PATH. If it is not on PATH, ask where the person put the smitten file. If they cannot say, ask what the folder is called and where they think it sits, such as Downloads, and look there yourself. Run `smitten --version` there by full path, and save that folder as `install` in the user's `user.smit.json`. Say in one line what you found.
2. **Pandoc and Typst.** If a line says "not found" or "older than", say which program. Run `install deps` and give the person, in plain words, the install command for their system and the official page it prints. Say "tell me when it is installed". Then run `smitten --version` again. Never install anything unasked.
3. **If you cannot run programs,** say so. Tell the person in one sentence to ask whoever set smitten up for an app that can, and stop. Never pretend.
4. **Tell the person once:** the app may ask permission before each program you run, and you will say what you are running. Your files go only to the AI service they already use, which sees the text of every document, draft and finished file you read. smitten itself sends nothing anywhere: only `install fonts` goes online, to download a font when you ask, and it says nothing about your documents. Start with documents that hold no photos of children and no personal details.
5. **Already set up?** Run `smitten config --json`. If it lists a workspace, do not set another up. Say in one line what you found. Run `smitten start-here` for the tree and where to go next, and `smitten <thing> man` for detail. Read the newest doc's `CHANGELOG.md`, `iterations/`, `reviews/` and `intake.smit.json`, and name the next step.
6. **New setup.** Ask where to keep their documents. Suggest a Documents folder and name it. Then run `workspaces new` on it. It makes `documents/` for their docs, apart from the exports, readers and feedback folders.
7. **Show a real PDF first.** Run `smitten config --workspace sample --json`. If it lists docs (a dev build), run `export` `<doc> --workspace sample --preview`, and give the full path of the file if you cannot open it. A plain binary has no `sample`: `config` exits 2. Then skip this step, offer to bring in an old document, and never search the disk for a checkout.
8. **End** by saying what to say next, such as "bring in an old document" or "start a new document".

If the operating system blocks the download as unsigned, give the steps for that system and say they are still to be checked.

Say a result only with the command's output in front of you.