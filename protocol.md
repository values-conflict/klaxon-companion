# Klaxon Twist Wi-Fi protocol

What the Klaxon Twist power assist speaks on its own Wi-Fi network, as used by the vendor's web app at http://webapp.klaxon-twist.com/.  This is unofficial documentation, worked out from the client side only: it records what that app sends and what it does with the replies, so anything the app ignores is a blank here too.

Citations name a file of that app, a line number, and a snippet found on that line; see [Sources](#sources) for the exact versions.

## Terms

- "Twist" -- the power assist itself, which attaches to a wheelchair (under it or in front of it)
- "master" -- the Twist's ESP32, which runs the Wi-Fi access point and the server
- "drive" -- the motor controller, with firmware of its own
- "command" (or "slave") -- whatever is used to steer: a joystick controller ("BaseCommand"), a handlebar, an attendant throttle, etc

## Transport

- WebSocket to `ws://192.168.1.1:1337/` over the Twist's access point (`socket.js:2`, `var url = "ws://192.168.1.1:1337/";`)
- messages are text, with fields separated by `;`, and the first field says what the message is (`socket.js:294`, `var splitted = data.split(";");`)
- most requests end with a `;`, but not all of them (`start`, `reqData1`, etc), so send each exactly as shown
- binary frames are only used for [log download and firmware upload](#binary-frames)
- **there is no authentication**: being on the Wi-Fi network is all it takes to send any command (the web app's "user levels" are only a cookie in the browser, `main.js:1458`, `if (checkCookie("userLevel")) {`)

Fields below are numbered with the message type as field 0.  For `1` and `2` replies, the web app drops the type before indexing (`socket.js:325`, `splitted.shift();`), so the indexes in its code are one lower.

## Session

### One client at a time

A server which accepts the connection says `connection accepted` (`socket.js:315`, `case "connection accepted":`).  One which won't says `NOTAVAILABLE`, at which the web app closes the socket (`socket.js:957`, `case "NOTAVAILABLE":`) and asks for a check that no other web app is connected (`assets/js/languages.js:1150`, `check that no other Webapp is connected`).

### Connecting

On open, the web app sends these, in order (`socket.js:112`, `doSend("SERIALNUMBER;");` through `socket.js:130`, `doSend("DISTR_MAX_SPEED;");`):

```text
SERIALNUMBER;
VERSION;MASTER;
VERSION;DRIVE;
VERSION;PARAMETERS;
VERSION;BASECOMMAND;
VERSION;HANDLEBAR;
VERSION;ATTENDANT;
MAC;MASTER;
MAC;BASECOMMAND;
MAC;HANDLEBAR;
MAC;ATTENDANT;
GET_TWIST_TYPE;
start
DISTR_MAX_SPEED;
```

It then polls `reqData1` every 500ms and `reqData2` every 1000ms (`main.js:2022`, `setInterval(reqData1, 500);`), and sends no other keepalive.

## Live data

A dashboard needs only `reqData1`, `reqData2`, `SlaveUpdate`, and (for the headlights and speed limit) `start` and `DISTR_MAX_SPEED;`.

All distances and speeds are metric; the web app converts for display by multiplying by 0.621371 (`main.js:1191`, `unitMultiplier = 0.621371;`).

### Speed

Request `reqData1`, reply `1;<speed>`, in km/h (`socket.js:321`, `(splitted[0] * unitMultiplier).toFixed(1)`).

### Status

Request `reqData2`, reply `2;...`:

| *field* | *meaning* | *notes* |
| --- | --- | --- |
| 1 | encoder connected | name from the comment below; no visible effect |
| 2 | command battery | name from the comment; unused (see `SlaveUpdate`) |
| 3 | command charging | name from the comment; unused |
| 4 | battery voltage | volts (`socket.js:333`, `splitted[3];`) |
| 5 | estimated range | km (`socket.js:336`, `splitted[4] * unitMultiplier`) |
| 6 | main battery | percent, remapped for display (`socket.js:339`, `var mbat = splitted[5];`) |
| 7 | trip | tenths of a km (`socket.js:345`, `parseInt(splitted[6]) / 10`) |
| 8 | odometer | tenths of a km (`socket.js:348`, `parseInt(splitted[7]) / 10`) |
| 9 | unknown | never read |
| 10 | current | evidently tenths of an amp, given the power formula below |

The names of fields 1-3 come from a comment quoting what looks like the server's own `sprintf`, whose names for fields 4-7 agree with how the app uses them (`socket.js:324`, `wc.isEncoderConn(), wc.getCmdBatt()`).  The comment is older than the format: it has no `;` after the leading `2`, and it stops at the trip.

The web app remaps the main battery percentage before showing it (`main.js:238`, `function remapBattery(perc) {`), so anything which should agree with it needs to do the same:

- above 84 shows as 100
- 50 through 84 is stretched linearly over 50 through 100
- below 50 is shown as-is

Power in watts is field 10 times field 4, divided by 10 (`socket.js:353`, `power = parseFloat(splitted[9]) * parseInt(splitted[3]) / 10;`), shown as zero when under 10W either way (`socket.js:355`, `if (Math.abs(power) < 10) {`).

### Connected command

`SlaveUpdate;<type>;<battery>;<charge>` arrives without the web app ever asking for it by name.

| *type* | *name in code* | *label shown* |
| --- | --- | --- |
| 0 | `Disconnected` | Command Disconnected |
| 1 | `BaseCommand` | Controller |
| 2 | `Handlebar` | Handlebar |
| 3 | `AnalogJoy` | Analog Joystick |
| 4 | `SteeringModule` | Steering Module |
| 5 | `Attendant` | Caregiver throttle |

The type codes are from `socket.js:1166`, `function getSlaveName(code) {`.

- `<battery>` is a percentage, shown without remapping (`socket.js:733`, `splitted[2] + " %"`)
- `<charge>` is `0` while charging: the charging icon is shown when it is `0` and a command is connected (`socket.js:748`, `if (splitted[3] == "0" && splitted[1] != "0") {`)

### Speed limit

The limit is not sent as such; the web app works it out from the connected command:

- handlebar: the lower of the handlebar maximum (field 6 of `start`) and the distributor maximum (`DISTR_MAX_SPEED;`) (`socket.js:763`, `Math.min(maxHandlebarSpeed, distributorMaxSpeed)`)
- joystick controller: a flat 6 km/h (`socket.js:766`, `(6 * unitMultiplier)`)

## Settings

Request `start`, reply `start;...` with the current settings (`socket.js:363`, `//response: start;$PARAM_SPEED_PUSHMODE;`):

| *field* | *setting* | *set with* | *values* |
| --- | --- | --- | --- |
| 1 | push assist, force to start | `PARAM_SPINTA_FORCE_TO_START` | 1-3 (low, medium, high) |
| 2 | push assist, force to stop | `PARAM_SPINTA_FORCE_TO_STOP` | 1-3 |
| 3 | joystick steering | `PARAM_BASECOM_STEER` | 1-3 |
| 4 | joystick electronic brake | `PARAM_JOY_EBRAKE` | 0-3 |
| 5 | handlebar acceleration | `PARAM_HBAR_MODE` | 1-3 |
| 6 | handlebar maximum speed | `PARAM_HBAR_MAX_SPEED` | km/h |
| 7 | handlebar motor brake | `PARAM_HBAR_BRAKE` | 0-3 |
| 8 | handlebar electronic brake | `PARAM_HBAR_EBRAKE` | 0-3 |
| 9 | headlights | `PARAM_HEADLIGHTS` | 0 is off, anything else is on |
| 10 | joystick sound | `PARAM_BASECOM_SOUND` | 0 is off, 1 is on |
| 11 | attendant brake | `PARAM_ATT_BRAKE` | 1-3 |
| 12 | attendant maximum speed | `PARAM_ATT_MAX_SPEED` | 1-3 |
| 13 | attendant maximum gear | `PARAM_ATT_MAX_GEAR` | 0-3 |

A setting is written with `<name>;<value>;` (`main.js:894`, `doSend(el.parameter + ";" + el.value + ";"`), and the web app follows a batch of them with `SAVE_SETTINGS_COMPLETE` (`main.js:900`, `doSend("SAVE_SETTINGS_COMPLETE")`).  The distributor's cap on speed is written with `PARAM_DISTR_MAX_SPEED` and read back with `DISTR_MAX_SPEED;` instead of being part of this reply.

What each low/medium/high level means is itself adjustable, through another set of `PARAM_` names on a debug page (`static_variables.js:31`, `var params = [`).

### Headlights

`PARAM_HEADLIGHTS;1;` turns them on (`main.js:1296`, `doSend("PARAM_HEADLIGHTS;1;"`) and `PARAM_HEADLIGHTS;0;` turns them off (`main.js:1290`, `doSend("PARAM_HEADLIGHTS;0;"`), with no `SAVE_SETTINGS_COMPLETE` afterwards.  The current state is field 9 of a `start` reply.

The web app flips its button without waiting for an answer, and only sends `start` on connect (and from its debug page, `main.js:1113`, `doSend("start")`).

## Identity

| *request* | *reply* | *notes* |
| --- | --- | --- |
| `SERIALNUMBER;` | `SERIALNUMBER;<serial>` | `socket.js:933`, `var serialNumber = splitted[1];` |
| `VERSION;<part>;` | `VERSION;<part>;<version>` | `MASTER` and the commands use `x.y.z`, `DRIVE` and `PARAMETERS` a plain number; `BASEFW` asks for the drive's base firmware |
| `MAC;<part>;` | `MAC;<part>;<mac>` | `0:0:0:0:0:0` means none (`socket.js:881`, `splitted[2] != "0:0:0:0:0:0"`) |
| `GET_TWIST_TYPE;` | `GET_TWIST_TYPE;<type>` | `n` is a Twist, `r` a Twist R (`socket.js:948`, `if (splitted[1] == 'n') {`) |
| `DISTR_MAX_SPEED;` | `DISTR_MAX_SPEED;<km/h>` | the web app disregards values outside 6-20 (`socket.js:904`, `distributorMaxSpeed = parseInt(splitted[1]);`) |
| `DRIVE_ALARM;` | `DRIVE_ALARM;<code>;<node>` | `socket.js:944`, `showAlarmCode(splitted[1], splitted[2]);` |

The web app writes in response to some replies, which a client copying its behaviour should know about:

- a master older than 1.4.4 is sent `CMD_BATTERY_MODE;1;` (`socket.js:836`, `doSend("CMD_BATTERY_MODE;1;");`)
- a handlebar maximum above the distributor maximum gets lowered to it (`socket.js:916`, `doSend("PARAM_HBAR_MAX_SPEED;"`)

## Diagnostics

After `startDiagnostics` (`main.js:684`, `doSend("startDiagnostics")`), the server reports on the individual parts.  The web app has no message to stop it again.

- `d;<serial>;<speed>;<current>;<volts>;<analog1>;<analog2>;<inputs>;<outputs>;<battery>;<card detect>;<card test>` -- the drive, with `<inputs>` and `<outputs>` as bit fields (`socket.js:583`, `case "d"://diagnostica`)
- `m;<battery>;<card detect>;<card test>` -- the master (`socket.js:647`, `case "m":`)
- `j;<flags>;<battery>;<usb>;<temperature>` -- the joystick controller, where `<flags>` is a string of ten `0`/`1` characters: left NC, left NO, right NC, right NO, front NC, front NO, back NC, back NO, charge, button (`socket.js:653`, `case "j":`)
- `h;<analog>;<brake>;<battery>;<charge>;<button>;<usb>;<temperature>` -- the handlebar (`socket.js:675`, `case "h":`)

## Other messages from the server

| *message* | *meaning* |
| --- | --- |
| `SlaveConnected;<command>` | `handlebar` or `basecommand` appeared (`socket.js:790`, `case "SlaveConnected"`) |
| `SlaveDisconnected;<command>` | `handlebar`, `basecommand`, `attendant`, or `all` went away (`socket.js:801`, `case "SlaveDisconnected"`) |
| `obstacle detected` | the web app beeps (`socket.js:692`, `case "obstacle detected":`) |
| `INCOMPATIBLEVERSIONS` | firmware parts don't match, and the Twist is unusable until the update is finished (`socket.js:728`, `case "INCOMPATIBLEVERSIONS":`) |
| `logMessage...` | log lines once `ENABLE_WS_LOGGING;` is sent, with the text after a `<logMessage>` marker (`socket.js:1242`, `message = data.split("<logMessage>")[1]`) |
| `modbus;...` | a controller register: field 2 is its number (in decimal) and field 3 its value (`socket.js:578`, `parseInt(data.split(";")[2]).toString(16);`) |
| `H;...` | only logged by the web app (`socket.js:689`, `case "H":`) |
| `version;...` | deprecated form of the version reply (`socket.js:553`, `case "version"://deprecated`) |

## State-changing commands

These change how the Twist drives, what it trusts, or what it runs.  A client which is only meant to show information (and work the headlights) has no business sending any of them.

| *message* | *effect* |
| --- | --- |
| `RESET_TRIP;` | zeroes the trip counter (`main.js:1314`, `doSend("RESET_TRIP;"`) |
| `<name>;<value>;`, `SAVE_SETTINGS_COMPLETE` | [drive settings](#settings), including `PARAM_DISTR_MAX_SPEED` |
| `CMD_BATTERY_MODE;1;` | sets the command battery mode on firmware before 1.4.4 (`socket.js:836`, `doSend("CMD_BATTERY_MODE;1;");`) |
| `TEST_SOUND;` | plays a sound (`main.js:1140`, `doSend("TEST_SOUND;"`) |
| `sound;0;`, `sound;1;` | joystick sound before 1.2.0 (`main.js:1260`, `doSend("sound;1;"`) |
| `ENABLE_REAR_10KMH;`, `DISABLE_REAR_10KMH;` | rear 10 km/h mode (`main.js:424`, `doSend("ENABLE_REAR_10KMH;"`) |
| `TWIST_TYPE;r;`, `TWIST_TYPE;n;` | switches between Twist R and Twist (`main.js:464`, `doSend("TWIST_TYPE;r;"`) |
| `CHANGE_BASECOMMAND_SIDE;` | swaps the joystick controller's side (`main.js:1127`, `doSend("CHANGE_BASECOMMAND_SIDE;"`) |
| `RESET_STEERING_SENSOR;` | resets the steering sensor (`main.js:1133`, `doSend("RESET_STEERING_SENSOR;"`) |
| `ENABLE_PAIRING;`, `RESET_PAIRING;` | command pairing (`main.js:1381`, `doSend("ENABLE_PAIRING;"`) |
| `CHANGE_WIFI_SETTINGS;<ssid>;<password>;` | renames the access point; the web app only lets you choose the SSID, deriving the password from the serial number (`main.js:1102`, `doSend("CHANGE_WIFI_SETTINGS;"`) |
| `RESET_WIFI_SETTINGS;` | resets the access point (`main.js:401`, `doSend("RESET_WIFI_SETTINGS;"`) |
| `ENABLE_WS_LOGGING;`, `DISABLE_WS_LOGGING;` | log messages over the socket (`main.js:408`, `doSend("ENABLE_WS_LOGGING;"`) |
| `resetEepromParams`, `resetEepromVersions` | wipes stored parameters or versions (`main.js:389`, `doSend("resetEepromParams"`) |
| `REBOOT_MASTER;` | reboots the ESP32 (`main.js:439`, `doSend("REBOOT_MASTER;"`) |
| `RESET_SERIAL;<letter>;<letter>;<number>;` | rewrites the serial number (`main.js:486`, `doSend("RESET_SERIAL;"`) |
| `MODBUS_WRITE;<register>;<value>;` | raw write to a controller register (`main.js:453`, `doSend("MODBUS_WRITE;"`) |

## Binary frames

### Log download

The server sends `STARTPRINTLOG;`, then the log as binary frames of text, then `ENDPRINTLOG;` (`socket.js:284`, `data.text().then(text => {`).  The page's buttons to request (`PRINTLASTLOG;`) and clear (`CLEARLOGS;`) logs are commented out (`index.html:244`, `doSend('PRINTLASTLOG;')`).

### Firmware upload

| *frame* | *bytes* |
| --- | --- |
| start | `0x01`, type (`update.js:604`, `bytearray[0] = 0x01;`) |
| data, repeated every 400ms | `0x02`, up to 13KiB of the file (`update.js:619`, `1024 * 13`) |
| end | `0x03`, type, version low byte, version high byte (`update.js:655`, `bytearray[0] = 0x03;`) |

The type is 0 for the master, 1 for the drive, and 2 for parameters (`update.js:576`, `if (updateType == "master") {`).  The server answers `UPDATE_FIN_RECEIVED` (`socket.js:702`, `case "UPDATE_FIN_RECEIVED":`).

## Sources

The files of the web app which this describes, as served from http://webapp.klaxon-twist.com/:

| *file* | *Last-Modified* | *SHA-256* |
| --- | --- | --- |
| `index.html` | 2026-12-24T08:06:33Z | `d15e4c8660976661c260ec12e0b535b09640e0d7e44e6b3698eb514917dc2f76` |
| `main.js` | 2026-09-28T09:36:48Z | `36d245be29b156f2fd3d078db1bda48f94dd05513a7b9d3344fe93073376eda3` |
| `socket.js` | 2023-08-11T08:18:32Z | `0f1c10b87d6e03b95dcc76d674ee768719e049063adb4195dc9685fa015bd2f9` |
| `driveProfiles.js` | 2023-08-11T08:18:23Z | `7ec43adce1e9edce311f5f119403155249f5f0e2c94d5f5c3990b68eb5d557b4` |
| `functions.js` | 2023-08-11T08:18:23Z | `d1a6afaea90f6ebb52a6e37c2b79fee44d1e3400463fc09dbfd1c57cc3e3a20e` |
| `static_variables.js` | 2025-05-13T10:07:09Z | `9974e67aaa532a29324b11d19919046cb67ef79d25102f10c2f4d70736572247` |
| `update.js` | 2023-08-11T08:18:23Z | `d99b27c8ca57c922c96f2a2baf1b168a99b6a7f4f8a56170d9e40b85553dda46` |
| `assets/js/languages.js` | 2023-11-20T15:43:34Z | `1eb72735c653f874bec63531e022669f9297b3ae7eecb8ca36088df7b2d3b004` |
