# iCode

System to create interface to scaffolding command line.

How it works? Use a config/operations.yaml to define:

- Apps
- The source path to run
- The command line operations
- Their params and whether they are flag or entry

Then, run. Simple as it is.

## Basic config/apps.yaml structure

The minimal structure to declare your apps config yaml file:

```yaml
apps:
  - name: "My App"
    dir: "../mayapp"
    operations:
      - name: "Create new module"
        # dir: "../ui.edu.com/api" -> optional for specific operations
        cmd: ["go", "run", "cmd/autogen/main.go", "createModule"]
        params:
          - param: "-path"
            label: "Name of the URL/folder"
            required: true
          - param: "-name"
            label: "Module name"
            required: true
          - param: "-route"
            label: "Should appear in the sidebar?"
            isFlag: true
            # required: true has no effect, once it would obligate having true value
```
