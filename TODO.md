<!-- remove from file when complete; keep a double space between TODO entries so they're more readable / digestible -->
<!-- sub-bullets (2-space indent, `-`, cuddled -- no blank line between parent and sub-bullets, nor between sibling sub-bullets) are for related side notes subordinate to the main item but distinct enough to stand alone -- use a semicolon continuation for the same thought, a sub-bullet for a related angle, and a new top-level entry for a separate concern -->

- pick the ESP32 board and screen
  - the headlight toggle needs some input (a touchscreen or a physical button)

- capture real traffic from the Twist to fill in what the web app doesn't show, and fold it into `protocol.md`
  - exact reply framing (trailing `;`?), the `reqData2` fields the web app ignores, and any messages it receives but never handles
  - whether `SlaveUpdate` arrives unprompted or only while being polled
  - whether `PARAM_HEADLIGHTS` survives a power cycle without `SAVE_SETTINGS_COMPLETE`, and whether anything other than a client can change it (if so, re-send `start` periodically)

- the web app's error text implies the Twist only takes one client at a time, so a connected companion would lock the official web app out -- how should it let go? (a button, a screen toggle, a physical switch?)

- show battery status, which controller is connected (and that controller's battery status), speed, estimated range, etc

- toggle the headlight
