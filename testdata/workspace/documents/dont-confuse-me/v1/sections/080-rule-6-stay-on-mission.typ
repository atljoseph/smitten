== Rule 6: Stay on mission
<stay-on-mission>
A long chat drifts. The AI starts to narrate the past instead of doing the work. Keep it on the mission.

The mission is the one-sentence goal of the task you are on now. Write it down where you can see it.

+ Get on mission and stay on mission.
+ Narrating the past is off mission.
+ Do the most good, but do not over-extend.
+ Keep what the mission needs, and drop the rest.

Two ways to get back on mission:

+ Compact the chat. Ask the AI, in plain words, to shrink the conversation to what the mission needs. One sentence is enough: "Compact this chat to the mission, what is done and what is next." Some tools have a built-in command for it; check the tool's help.
+ Start a new session. Paste in a bootstrap context (a short note that gets a new session up to speed) and let the AI pick up at what is next.

A bootstrap context has four lines. "The rules" means the text of your rules file. Template:

```
Mission: <one line>
Rules: <the text of your rules file>
Done: <what is finished>
Next: <what comes next>
```

Filled in, it looks like this:

```
Mission: Fix the login bug in the web app.
Rules: (the text of your rules file)
Done: Found the bug. The fix passes the test.
Next: Open the pull request.
```

=== A compaction block
When you compact, tell the AI what to keep. Paste a block like this with your compact request, and fill in the lines in angle brackets. Some tools let you type it right after their compact command; check the tool's help.

```
Compact this chat. Keep me on task.
Mission: <one line>
Done: <what is finished>
Next: <what comes next>
Waiting on me: <each open question>
Protect my attention. Write like Strunk and White.
Understanding beats polish. Keep my intent.
Get on mission and stay on mission.
Narrating the past is off mission.
Do the most good, but do not over-extend.
Keep what the mission needs, then carry on.
```

Try it: ask your AI to compact this chat to the mission, what is done and what is next.