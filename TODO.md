<!-- remove from file when complete; keep a double space between TODO entries so they're more readable / digestible -->
<!-- sub-bullets (2-space indent, `-`, cuddled -- no blank line between parent and sub-bullets, nor between sibling sub-bullets) are for related side notes subordinate to the main item but distinct enough to stand alone -- use a semicolon continuation for the same thought, a sub-bullet for a related angle, and a new top-level entry for a separate concern; sub-sub-bullets are fine too -->

- pick the board and screen for my own wheelchair
  - wants: small, easy to charge, easy to turn on and off (which is also how the official web app gets a turn, since the Twist only takes one client), some way to toggle the headlight, and looking like a cheap hack so nobody steals or messes with it
  - candidates: M5StickS3 (needs a TinyGo target and some code for its power chip; 250mAh), or LILYGO T-Display-S3 (needs a battery and a switch added)

- boards to support out of the box; what decides it is whether TinyGo can give a board a network through Go's `net` package
  - first: M5StickS3, an ESP32-C3 "Super Mini" with an LED and a button (no screen, so cheapest and most disposable-looking), and M5Stack Core2 (built-in battery, and TinyGo already has its target and touch driver)
  - Wio Terminal, PyPortal, Matrix Portal M4, and Nano RP2040 have a separate Wi-Fi chip, and `protocol/` and `wsconn/` need no changes for them (under 400KB of flash); the Wio Terminal is the most interesting, with a screen, buttons, and a joystick
  - the Pico W family (including some Pimoroni badges) has no driver for `net`, so `wsconn/` would need to accept an already-made connection (`websocket.NewClient`)
  - not e-ink, which refreshes too slowly to show speed
  - for touchscreens, TinyGo's drivers cover FT6336, XPT2046, and four-wire resistive; others (like CST816) would need writing

- firmware on top of `protocol/`, with one file per board under `boards/`
  - a board only has to show a `State` and report a light toggle (`Session`'s `Update` and `Toggle`), so `ui/`, which draws onto any `drivers.Displayer`, is just how boards with screens do the showing
  - first thing on real hardware: leave it connected for hours and switch the Twist off and on under it, since `espradio` is young (fall back to C++ with Arduino if it can't cope)
  - the SSID and password are configuration, and must never be committed
  - once there is a firmware `main`, have CI build it for each board, and check that `govuln-mvs` can still see what it depends on, since it loads packages with Go rather than TinyGo

- capture real traffic from the Twist ([TESTING.md](TESTING.md)) to fill in what the web app doesn't show, and fold it into `protocol.md` and `faketwist/`
  - exact reply framing (trailing `;`?), the `reqData2` fields the web app ignores, and any messages it receives but never handles
  - whether `SlaveUpdate` arrives unprompted or only while being polled
  - whether `PARAM_HEADLIGHTS` survives a power cycle without `SAVE_SETTINGS_COMPLETE`, and whether anything other than a client can change it (if so, re-send `start` periodically)

- show battery status, which controller is connected (and that controller's battery status), speed, estimated range, etc

- toggle the headlight

- consider talking to the Twist over Bluetooth, instead of or as well as Wi-Fi: Klaxon's mobile app does, with the same capabilities
  - the protocol is unknown, including how close it is to `protocol.md`; an Android Bluetooth HCI snoop log of Klaxon's app would show it
  - TinyGo only does Bluetooth Low Energy (and the S3, C3, and C6 have nothing else), so this depends on that being what the Twist speaks
  - find out whether it counts against the one-client limit, and whether it is easier on a battery than Wi-Fi

- consider a companion companion app: a phone app which connects to our device over Bluetooth and is more active (and less annoying) than Klaxon's, with charging reminders, notifications, stats, and persistent state
  - the phone has to remember the last state itself, since our device and the Twist will often be off
  - `espradio` has Bluetooth Low Energy on the ESP32, C3, S3, and C6 (through TinyGo's `bluetooth` package); find out whether it can run alongside Wi-Fi (on the original ESP32, using it also takes 64KB of RAM away from the program)
  - only a paired phone should be able to read the state or toggle the light
  - if the Twist's own Bluetooth turns out to be usable, the app could talk to the Twist directly too

- consider supporting more than one device at once (a screen in one place and a headlight button in another, for example)
  - the Twist only takes one client, so one device would have to hold that connection and pass state and light toggles on to the others, over Bluetooth or ESP-NOW (which `espradio` also has), without letting a stranger's device join in
