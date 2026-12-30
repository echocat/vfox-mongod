local http = require("http")
local json = require("json")
local Semver = require("Semver")
local host = require("host")
local Target = require("Target")
local Version = require("Version")

local versions = {}

local cache_schema = 2
local cache_ttl = 24 * 60 * 60 -- 12 hours

function versions.__fetch()
    local target = Target.host()
    local arch = host.arch()

    local resp, err = http.get({
        url = "https://downloads.mongodb.org/full.json",
    })

    if err ~= nil then
        error("Failed to fetch versions: " .. err)
    end
    if resp.status_code ~= 200 then
        error("GitHub API returned status " .. resp.status_code .. ": " .. resp.body)
    end

    local body = json.decode(resp.body)

    local result = {}

    for _, version in ipairs(body.versions) do
        local note
        if version.production_release ~= true then
            note = "pre-release"
        elseif version.lts_release == true then
            note = "lts"
        end

        local candidate
        for _, download in ipairs(version.downloads) do
            if download.arch == arch then
                if download.edition == "base" or download.edition == "targeted" then
                    if download.archive and download.archive.url then
                        local _, download_target = pcall(Target.new, Target, download.target)
                        if target:equals(download_target) then
                            candidate = {
                                target_version = target.version,
                                download = download
                            }
                        elseif target:equals_base(download_target) and download_target.version and Version.cmp(target.version, download_target.version) >= 0 then
                            if not candidate or Version.cmp(download_target.version, candidate.target_version) > 0 then
                                candidate = {
                                    target_version = download_target.version,
                                    download = download
                                }
                            end
                        end
                    end
                end
            end
        end

        if candidate then
            result[version.version] = {
                production_release = version.production_release == true,
                note = note,
                release_notes = version.notes,
                edition = candidate.download.edition,
                url = candidate.download.archive.url,
                sha1 = candidate.download.archive.sha1,
                sha256 = candidate.download.archive.sha256,
            }
        end
    end

    return result
end

function cache_file_name()
    return host.path_join(host.cache_dir(), "versions-" .. Target.host_string() .. "-" .. host.arch() .. ".json")
end

local function valid_cache(cache, now)
    if type(cache) ~= "table" or cache.schema ~= cache_schema or type(cache.versions) ~= "table" then
        return false
    end
    if type(cache.created) ~= "number" or cache.created > now or now - cache.created >= cache_ttl then
        return false
    end
    for version, entry in pairs(cache.versions) do
        if type(version) ~= "string" or type(entry) ~= "table" then
            return false
        end
        if type(entry.production_release) ~= "boolean" or type(entry.url) ~= "string" then
            return false
        end
    end
    return true
end

function versions.__get_all()
    local now = os.time()
    local cache_fn = cache_file_name()

    local cache
    local cache_json, _ = host.read_file(cache_fn)
    if cache_json then
        local djOk, cached = pcall(json.decode, cache_json)
        if djOk and valid_cache(cached, now) then
            cache = cached
        end
    end

    if not cache then
        cache = {
            schema = cache_schema,
            created = now,
            versions = versions.__fetch(),
        }

        local f, err = io.open(cache_fn, "w")
        if not f then
            error("Cannot open " .. cache_fn .. " for storing the cache inside: " .. tostring(err))
        end
        f:write(json.encode(cache))
        f:close()
    end

    return cache.versions
end

function versions.get_all()
    local result = {}
    local parsed = {}

    for key, value in pairs(versions.__get_all()) do
        value.version = key
        parsed[key] = Semver:new(key)
        table.insert(result, value)
    end

    table.sort(result, function(a, b)
        if a.production_release ~= b.production_release then
            return a.production_release
        end
        local order = Semver.cmp(parsed[a.version], parsed[b.version])
        if order ~= 0 then
            return order > 0
        end
        return a.version > b.version
    end)

    -- vfox resolves @latest to the first entry, regardless of its note.
    if not result[1] or not result[1].production_release then
        return {}
    end
    result[1].note = "latest"
    return result
end

function versions.get(version)
    local prefix = Semver.partial_prefix(version)
    if version == "latest" or version == "current" then
        local latest = versions.get_all()[1]
        if not latest then
            error("Currently there is no information about the latest version available. You need to explicitly point to a version.")
        end
        return latest
    elseif prefix then
        for _, candidate in ipairs(versions.get_all()) do
            if candidate.production_release and candidate.version:sub(1, #prefix) == prefix then
                return candidate
            end
        end
    else
        local result = versions.__get_all()[version]
        if result then
            result.version = version
            return result
        end
    end
    error(string.format("Version %s does not exist for %s/%s", version, Target.host_string(), host.arch()))
end

return versions
