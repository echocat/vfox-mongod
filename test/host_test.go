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
