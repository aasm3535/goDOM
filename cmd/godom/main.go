package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const mainTemplate = `package main

import (
	"fmt"
	"syscall/js"

	"github.com/aasm3535/godom/godom"
)

func main() {
	c := make(chan struct{}, 0)
	fmt.Println("App Initialized")

	render := func() {
		vnode := godom.H("div", nil,
			godom.H("h1", nil, "Welcome to {{PROJECT_NAME}}"),
			godom.H("p", nil, "Edit main.go to start building!"),
		)
		godom.Render(vnode, "app")
	}

	render()
	<-c
}
`

const indexTemplate = `<!DOCTYPE html>
<html>
<head>
	<meta charset="utf-8">
	<title>{{PROJECT_NAME}}</title>
</head>
<body>
	<div id="app">Loading...</div>
	<script src="wasm_exec.js"></script>
	<script>
		const go = new Go();
		WebAssembly.instantiateStreaming(fetch("main.wasm"), go.importObject).then((result) => {
			go.run(result.instance);
		});
	</script>
</body>
</html>
`

const goModTemplate = `module {{PROJECT_NAME}}

go 1.21

require github.com/aasm3535/godom v0.0.0
`

func main() {
	createCmd := flag.NewFlagSet("create", flag.ExitOnError)
	
	if len(os.Args) < 2 {
		fmt.Println("expected 'create' subcommand")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "create":
		createCmd.Parse(os.Args[2:])
		args := createCmd.Args()
		if len(args) < 1 {
			fmt.Println("Please provide a project name")
			os.Exit(1)
		}
		createProject(args[0])
	default:
		fmt.Println("expected 'create' subcommand")
		os.Exit(1)
	}
}

func createProject(name string) {
	fmt.Printf("Creating project %s...\n", name)

	// Create directory
	if err := os.Mkdir(name, 0755); err != nil {
		if os.IsExist(err) {
			fmt.Printf("Directory %s already exists\n", name)
		} else {
			panic(err)
		}
	}

	// Create main.go
	mainContent := strings.ReplaceAll(mainTemplate, "{{PROJECT_NAME}}", name)
	writeFile(filepath.Join(name, "main.go"), mainContent)

	// Create index.html
	indexContent := strings.ReplaceAll(indexTemplate, "{{PROJECT_NAME}}", name)
	writeFile(filepath.Join(name, "index.html"), indexContent)

	// Create go.mod
	modContent := strings.ReplaceAll(goModTemplate, "{{PROJECT_NAME}}", name)
	writeFile(filepath.Join(name, "go.mod"), modContent)

	fmt.Println("Project created successfully!")
	fmt.Println("To get started:")
	fmt.Printf("  cd %s\n", name)
	fmt.Println("  # Copy wasm_exec.js from your Go installation")
	fmt.Println("  GOOS=js GOARCH=wasm go build -o main.wasm main.go")
}

func writeFile(path string, content string) {
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	f.WriteString(content)
}
