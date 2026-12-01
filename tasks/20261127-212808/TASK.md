# Help menu

- STATUS: CLOSED
- PRIORITY: 100
- TAGS: improvement experimental

Whenever the user presses F1, the program should resize to the maximum height (maxHeight := ((font.LineSize()) * float32(max_displayed_items)) + font.Em(1)), a box should be displayed over the scroll (don't render the scroll, render the help menu).
This box should display the available controls to the user.
Also, on the main input, 'F1 for help' should be displayed to the left of the program count, in DarkGray (update the theme struct to have a field specifically for the background and text color of this text).
Pressing F1 while the help menu is active closes it (it's a toggle), ESC also closes it.
