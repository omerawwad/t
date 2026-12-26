# T Dev By Omer
> t is a set of terminal bash dev tools implemented in golang that can help software engineers along the planning, development, deployment process.

## Implementation
> the project should be implemented with golang with all its best practices and redy to scale for new tools.

## How To Use
> After installing t-dev you can use its tools from  terminal for example for using project tool u can use `t-dev project my-project`.

## Tools

### 1. t-dev project 
A tool that help managing your projects it by default create and read from directory ~/projects with different options
- default project structure 
```txt
project-name/repo/code project-name/utils project-name/.s with files project-name/repo/code/__plan.md, __tasks.md, __notes.md  
```
- you can open project by `t-dev project project-name` withh tab to auto complete project name while typing the command. it open it in tmux with 3 widows `c(project-name/repo/code)`, `main(project-name/repo/code)`, `server(project-name/repo/code)`. so it need to check if tmux is installed and install it if not
- you can list existing project by `t-dev project --list`
- you can create intialize a new project with same structure with `t-dev project --create`
- you can edit all the variables like projects default files and directories, default tmux widows and thier open dir, ... with `t-dev project --config`
