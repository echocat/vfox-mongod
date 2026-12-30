package test

import (
	"path/filepath"
	"testing"
)

func TestHost_cache_dir(t *testing.T) {
	for _, c := range []struct {
		name, osType, env, want string
	}{
		{"default", "linux", `HOME="user"`, "user/.vfox/cache"},
		{"windows", "windows", `HOME="other", USERPROFILE="profile"`, "profile/.vfox/cache"},
		{"custom home", "darwin", `VFOX_HOME="custom"`, "custom/cache"},
		{"explicit cache", "linux", `VFOX_HOME="custom", VFOX_CACHE="override"`, "override"},
	} {
		t.Run(c.name, func(t *testing.T) {
			tc := GivenContextWith(t, "../lib/host.lua")
			tc.OsType = c.osType
			tc.ShouldEvaluateTo(t, `
				local env = {`+c.env+`}
				os.getenv = function(key) return env[key] end
				t.is_mise = function() return false end
				t.mkdirs = function(path) return path end
				return t.cache_dir()
			`, filepath.Join(c.want, "echocat-vfox-mongod"))
		})
	}
}

func TestHost_cache_dir_legacy_and_mise(t *testing.T) {
	for _, c := range []struct {
		name, osType, env, plugin, want string
		mise                            bool
	}{
		{"legacy vfox", "linux", `HOME="user"`, "user/.version-fox/plugin/mongod", "user/.version-fox/cache", false},
		{"windows legacy vfox", "windows", `USERPROFILE="C:/Users/Person"`, "c:/users/person/.VERSION-FOX/plugin/mongod", "C:/Users/Person/.version-fox/cache", false},
		{"current vfox", "linux", `HOME="user"`, "user/.vfox/plugin/mongod", "user/.vfox/cache", false},
		{"not a legacy child", "linux", `HOME="user"`, "user/.version-fox-other/plugin/mongod", "user/.vfox/cache", false},
		{"explicit home", "linux", `HOME="user", VFOX_HOME="custom"`, "user/.version-fox/plugin/mongod", "custom/cache", false},
		{"explicit cache", "linux", `HOME="user", VFOX_CACHE="override"`, "user/.version-fox/plugin/mongod", "override", false},
		{"mise ignores vfox variables", "linux", `HOME="user", VFOX_HOME="bad", VFOX_CACHE="badcache"`, "user/.version-fox/plugin/mongod", "user/.cache/mise", true},
		{"mise explicit cache", "linux", `HOME="user", MISE_CACHE_DIR="mise-cache", VFOX_HOME="bad", VFOX_CACHE="badcache"`, "user/.version-fox/plugin/mongod", "mise-cache", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			tc := GivenContextWith(t, "../lib/host.lua")
			tc.ShouldEvaluateTo(t, `local env = {`+c.env+`}; os.getenv = function(key) return env[key] end
   RUNTIME = {osType="`+c.osType+`", pluginDirPath="`+c.plugin+`"}
   t.is_mise = function() return `+map[bool]string{true: "true", false: "false"}[c.mise]+` end
   t.mkdirs = function(path) return path end
   return t.cache_dir()`, filepath.Join(c.want, "echocat-vfox-mongod"))
		})
	}
}
