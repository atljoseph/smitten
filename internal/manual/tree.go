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
├── Library            what your docs use
│   ├── docs           list{jw} · new{as! w}
│   ├── search{jwad}
│   ├── workspaces     list{j} · show{j} · new
│   ├── assets         list{jwad} · new{dw}
│   ├── image          list{jwad} · show{jwd} · add{alt! dw} · update{dw} · remove{dw} · convert{out!}
│   ├── qr             list{jwad} · encode{out!} · decode{j}
│   ├── themes         list{jwad} · show{jw} · gallery{w} · new{name! from! w j}
│   │   ├── fonts      list{jwad} · gallery{w}
│   │   ├── colors     list{jwad} · new{w}
│   │   ├── headers    list{jwad} · gallery{w} · new{w}
│   │   └── footers    list{jwad} · gallery{w} · new{w}
│   ├── roles          list{jwad} · show{jw} · new{name! from! w d j} · weights{j}
│   └── syntax         list{j} · show · find{j} · try · gallery
│       └── templates  list{j} · show · gallery
│
├── Workbench          working on a doc, in order
│   ├── extract
│   ├── config{jw}     set{dw}
│   ├── preview{w}
│   ├── open{w}        list{j}
│   ├── vet{jw}
│   │   └── rules      list{j} · show
│   ├── reviews        list{jwd} · show{jw} · save{reviewer! file! jw} · close{jw} · reopen{jw}
│   ├── iterations     list{jwd} · show{jw} · save{file! jw}
│   ├── compare
│   └── export{w}
│       └── formats    list{j}
│
└── Utilities          help and setup
    ├── start-here
    ├── man            list{j} · show
    ├── skills         list{j} · show
    ├── install        agent · fonts{w} · deps{j}
    ├── tidy{jw}
    ├── version{j}
    └── completion     bash · zsh · fish · powershell
`
