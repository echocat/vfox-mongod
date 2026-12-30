package test

import (
	"fmt"
	"testing"
)

func givenReleases(t *testing.T, releases string) *Context {
	t.Helper()
	t.Setenv("MONGOD_TARGET", "windows")
	t.Setenv("MONGOD_ARCH", "amd64")
	tc := GivenContext(t)
	tc.ShouldEvaluate(t, fmt.Sprintf(`
require("host").cache_dir = function() return %q end

local function release(version, production, current)
    return {
        version = version, production_release = production, current = current,
        downloads = {{
            target = "windows", arch = "x86_64", edition = "base",
            archive = {url = "https://example.org/" .. version},
        }},
    }
end
local body = require("json").encode({versions = {%s}})
require("http").get = function()
    require("http").get = function() error("Expected a cache hit") end
    return {status_code = 200, body = body}
end

PLUGIN = {}
dofile("../hooks/available.lua")
dofile("../hooks/pre_install.lua")
`, t.TempDir(), releases))
	return tc
}

const releases = `
    release("9.1.0-alpha1", false),
    release("8.0.9", true),
    release("8.4.0", false),
    release("9.0.9", true, true),
    release("8.0.40", true, true),
    release("8.3.18", true, true),
    release("8.0.41-rc2", false),
    release("8.0.41-rc10", false),
`

func TestVersions_available(t *testing.T) {
	tc := givenReleases(t, releases)
	tc.ShouldEvaluateTo(t, `
local result = {}
for _, v in ipairs(PLUGIN:Available({})) do
    table.insert(result, v.version .. (v.note == "latest" and " (latest)" or ""))
end
return result`, []any{
		"9.0.9 (latest)", "8.3.18", "8.0.40", "8.0.9",
		"9.1.0-alpha1", "8.4.0", "8.0.41-rc10", "8.0.41-rc2",
	})
}

func TestVersions_preInstall(t *testing.T) {
	tc := givenReleases(t, releases)
	for _, c := range []struct{ request, expected string }{
		{"latest", "9.0.9"},
		{"current", "9.0.9"},
		{"9", "9.0.9"},
		{"8", "8.3.18"},
		{"8.0", "8.0.40"},
		{"8.0.9", "8.0.9"},
		{"8.4.0", "8.4.0"},
		{"9.1.0-alpha1", "9.1.0-alpha1"},
		{"8.0.41-rc2", "8.0.41-rc2"},
	} {
		t.Run(c.request, func(t *testing.T) {
			tc.ShouldEvaluateTo(t, fmt.Sprintf(`
local v = PLUGIN:PreInstall({version = %q})
return {v.version, v.url}`, c.request), []any{c.expected, "https://example.org/" + c.expected})
		})
	}
	for _, request := range []string{"9.9.9", "9.1", "8.4", "8.", "8x0"} {
		tc.ShouldEvaluateToError(t, fmt.Sprintf(`return PLUGIN:PreInstall({version = %q})`, request), "Version "+request+" does not exist")
	}
}

func TestVersions_noProductionRelease(t *testing.T) {
	tc := givenReleases(t, `release("8.1.0", false)`)
	// vfox treats the first available version as @latest, even if it is a development build.
	tc.ShouldEvaluateTo(t, `return #PLUGIN:Available({})`, float64(0))
	tc.ShouldEvaluateToError(t, `return PLUGIN:PreInstall({version = "latest"})`, "latest")
	tc.ShouldEvaluateToError(t, `return PLUGIN:PreInstall({version = "8"})`, "Version 8 does not exist")
	tc.ShouldEvaluateTo(t, `return PLUGIN:PreInstall({version = "8.1.0"}).version`, "8.1.0")
}

func TestVersions_invalidCache(t *testing.T) {
	for name, data := range map[string]string{
		"legacy":    `json.encode({created = os.time(), versions = {["8.0.0"] = {note = "latest"}}})`,
		"truncated": `'{"schema":2,'`,
		"timestamp": `json.encode({schema = 2, created = "invalid", versions = {}})`,
		"versions":  `json.encode({schema = 2, created = os.time(), versions = false})`,
		"entry":     `json.encode({schema = 2, created = os.time(), versions = {["8.0.0"] = false}})`,
		"flag":      `json.encode({schema = 2, created = os.time(), versions = {["8.0.0"] = {production_release = "false", url = "https://example.org/8.0.0"}}})`,
		"expired":   `json.encode({schema = 2, created = os.time() - 90000, versions = {}})`,
	} {
		t.Run(name, func(t *testing.T) {
			tc := givenReleases(t, `release("8.10.0", true), release("8.1.2", true)`)
			tc.ShouldEvaluateTo(t, fmt.Sprintf(`
local host = require("host")
local json = require("json")
local read = host.read_file
host.read_file = function()
    host.read_file = read
    return %s
end
return PLUGIN:Available({})[1].version`, data), "8.10.0")
			tc.ShouldEvaluateTo(t, `return PLUGIN:PreInstall({version = "8.1"}).version`, "8.1.2")
		})
	}
}
