package shim

var Programs = []string{"bun", "bunx", "composer", "docker", "gmake", "make", "npm", "npx", "pnpm", "pnpx", "uv", "uvx", "yarn"}

func IsProgram(name string) bool {
	for _, program := range Programs {
		if program == name {
			return true
		}
	}
	return false
}
