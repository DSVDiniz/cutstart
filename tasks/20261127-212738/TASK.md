# create a way to customize the program's theme via config file

- STATUS: CLOSED
- PRIORITY: 100
- TAGS: improvement

A json would be fine, but a custom .ini-like file where every line is a field of the struct would be best.
Especially if the color values could be written/parsed as #RRGGBB hex values.
This theme file should be created after the config folder is created/found and should be loaded before raylib window initializes.
If the theme file dos not exist at first, just use the default values that are already being set by the code at the moment.
