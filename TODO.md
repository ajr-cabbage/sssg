# TODO
- Implement basic asset copy, html generation and file operations
    + [x] Markdown -> HTML function: start with the most naive implementation. Can always reimplement with extensions, options, context, etc.
    + [x] Recursive directory copy
    + [x] Asset copy
- Implement guts of "init" command
    + [x] detect and create directory structure with default configuration
    + [x] generate directories using existing config.json
    + [x] copy default html template
    + [x] figure out how to save these on host machine during install, but for now, just get the directories and config made
- Early CLI implementaion
    + [x] "init" command
    + [x] "build" command
    + [x] "config" command
    + [x] "help" command
      + [x] main help
      + [x] command help
    + [x] skeleton "serve"
    + [x] "theme" command
- HTTP Server
    + [x] only GET on root of target folder - just doing file server to start
    + [x] wire in "serve" command
    + **ABANDONED** implement "detatch" flag - not advised for futur production use
    + [x] add "-p" flag or just do it as another parameter
    + [ ] probably remove the -p flag and just hav eit as a positional argument. adding the -p isn't ergonomic and it would be nicer if it was more like the tailscale cli. "sssg serve 8080" instead of "sssg serve -p 8080". no arg can still default to config. 
- Refine build functionality
    + [x] test and probably fix hyperlink functionality. May need to do some path replacement at build
        * used crude strings.CutPrefix implementation.
        * Should probably handle it at the file server level in the mux.
    + [x] implement extract title
    + [x] Get the title in to the directory tree and refine "printTree" function. 
    + [x] generate an index.html in target directory (will need to learn a little html)
      + need to record and store documents and paths generated during the build step.
      + This will be a shared memory resource that will need mutex protection.
      + Use this record to generate hyperlinks in index.html
    + [x] Make sidebar deterministic
- Layout, CSS, and theming
    + Will need to learn enough CSS to make a few shitty themes
    + [x] Start with a generic one so there's something to test with
    + [x] Add title bar and side bar to default and index templates
    + [x] Make and package a couple of well known color themes
- Add to configuration
    + [x] Add "basepath" or similar field to the config. When publishing to gihub pages, paths are all mucked up. Being able to add "/_repo-name_/" to every src and href should fix it.
      + default config
      + writeDocuments func
- Make build more flexible
  - [ ] make basepath a flag for the build command like ```sssg build --basepath="/"``` to override the config. This would make it convenient to test a build locally. Running into issues where build can only do the config basepath required for target deployment (gh pages). Local testing requires using config command to change basepath temporarily or modifying config.json. Consider extending this to other config elements that affect build step. This might mean a refactor of the argument parsing.
  - [ ] **In Progress** Making argument parser to facilitate the above funcitonality
