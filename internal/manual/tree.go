package manual

// CommandTree is the breadcrumb: every command of the CLI with the verbs it takes and the flag
// shorthand its verbs accept, in one text. The agent block carries it, so the map an agent sees
// and the map commands.md opens with are one text. The verbs are editorial: the drift test
// checks the command paths against the command table, not the shorthand. The legend of the
// shorthand follows the root line, so the key is read before the branches it decodes.
func CommandTree() string {
	return tree
}

const tree = `smitten               every command takes --help · --config
j --json · w --workspace · a --all-workspaces · d --doc <doc>[/<version>]
name! required
│
├── Library
│   ├── docs           list{jw} · new{as! w}
│   ├── assets         list{jwad} · new{dw}
│   ├── roles          list{jwad} · show{jw} · new{name! from! w d j} · weights{j}
│   ├── themes         list{jwad} · show{jw} · new{name! from! w j}
│   │   ├── fonts      list{jwad}
│   │   ├── colors     list{jwad} · new{w}
│   │   ├── headers    list{jwad} · new{w}
│   │   └── footers    list{jwad} · new{w}
│   └── workspaces     list{j} · show{j} · new
│
├── Workbench
│   ├── export{w}
│   │   └── formats    list{j}
│   ├── preview{w}
│   ├── vet{jw}
│   │   └── rules      list{j} · show
│   ├── reviews        list{jwd} · show{jw} · save{reviewer! file! jw} · close{jw} · reopen{jw}
│   ├── iterations     list{jwd} · show{jw} · save{file! jw}
│   ├── config{jw}
│   └── syntax         list{j} · show
│       └── templates  list{j} · show
│
└── Utilities
    ├── start-here
    ├── skills         list{j} · show
    ├── install        agent · fonts{w} · deps{j}
    ├── man            list{j} · show
    ├── compare
    ├── extract
    ├── image          list{jwad} · show{jwd} · add{alt! dw} · update{dw} · remove{dw}
    ├── qr             list{jwad} · encode{out!} · decode{j}
    ├── tidy{jw}
    ├── version{j}
    └── completion     bash · zsh · fish · powershell
`
