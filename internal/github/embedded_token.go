package github

// Empty in normal builds. scripts/build_lab.py uses a temporary Go build
// overlay to replace this declaration with the token from the local .env file.
// The resulting executable contains the token; changing it requires a rebuild.
// Never put a real token in this tracked source file.
var embeddedGitHubToken string
