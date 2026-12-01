# Improve programs cache refresh

- STATUS: CLOSED
- PRIORITY: 100
- TAGS: improvement

Currently, the cache system works as follows:
- if there's no cache file, create an empty one
    - start a goroutine that...
        - crawls through multiple folders in search of executables
        - stores their paths/metadata into an array (programs)
        - writes that array into the cache file
    - meanwhile, start raylib and show programs to the user asap
- if there's a cache file
    - load it into an array (programs)
    - start a goroutine that...
        - crawls through multiple folders in search of executables
        - checks whether there was and removed/modified/added programs
        - stores their paths/metadata into an array (programs)
        - if there were modifications, writes that array into the cache file

This works fine (mostly) but there's a chance of corrupting the cache file if the user quits too quickly.
We should first create a temporary cache at /tmp/cache_cutstart.tmp and only replace the old cache after we're done writing to it.