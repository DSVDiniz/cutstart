# Add versioning to theme loading/writing

- STATUS: CLOSED
- PRIORITY: 100
- TAGS: improvement

Right now, the program's theme needs to be deleted from the config folder whenever the struct is modified when a new feature is added or when something is removed that affects the theme.
By adding a version number, even if just an int, we can check if the theme version that is present on the user's config folder is new or old compared to the program's version.
After checking the version, if the user version is older/newer, comment it out and append the default theme to it, writing a comment at the top of the file explaining why this has happened.
