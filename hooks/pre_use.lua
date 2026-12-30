function PLUGIN:PreUse(ctx)
    local Semver = require("Semver")
    local installed = ctx.installedSdks or {}
    local prefix = Semver.partial_prefix(ctx.version)
    if not prefix or installed[ctx.version] then
        return { version = ctx.version }
    end

    local best
    for version in pairs(installed) do
        if version:sub(1, #prefix) == prefix then
            local candidate = Semver:new(version)
            if candidate and not candidate.stage and Semver.cmp(candidate, best) > 0 then
                best = version
            end
        end
    end

    -- Returning nil would let vfox pick a pre-release by prefix after all.
    return { version = best or ctx.version }
end
