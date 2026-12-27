# Testing against a real Twist

`twistcapture` connects to a Twist from a laptop, records every message in both directions, and finishes with what `protocol/` made of it all.  Apart from `-headlights`, it only sends requests which ask for something.

Do the first runs with the wheelchair parked.  For the moving run, start it before setting off and leave the laptop alone until you've stopped.

## Before going offline

The Twist's Wi-Fi has no internet, so build first:

```console
$ go build ./cmd/twistcapture
```

For a dry run, `go run ./cmd/faketwist` in another terminal, then:

```console
$ ./twistcapture -url ws://127.0.0.1:1337/ -poll 5s
```

## Connecting

1. open the official web app and note what it shows (main and controller battery, range, trip, odometer, headlights, and speed limit)
2. close it, since the Twist only takes one client at a time
3. join the laptop to the Twist's Wi-Fi network, and tell it to stay there despite the lack of internet
4. if the laptop is also wired to a network which uses `192.168.1.x`, unplug it, or `192.168.1.1` may reach your router instead

## Runs

Pipe each run through `tee -i`, which keeps Ctrl-C from killing `tee` before the summary is written.

### 1. Parked

```console
$ ./twistcapture | tee -i parked.log
```

Compare the summary with what the web app showed.

### 2. Moving

```console
$ ./twistcapture -poll 5m | tee -i moving.log
```

Drive around, with a hill if one is handy, keeping the laptop on the wheelchair.

### 3. Headlights

```console
$ ./twistcapture -headlights on -poll 10s | tee -i lights-on.log
```

Did the light come on?  Switch the Twist off and on again, rejoin its Wi-Fi, and see whether it still says the light is on:

```console
$ ./twistcapture -poll 5s | tee -i lights-after.log
```

Afterwards, `-headlights off` puts it back.

### 4. Things happening

```console
$ ./twistcapture -poll 5m | tee -i events.log
```

One at a time, writing down roughly when:

- unplug or switch off the controller, then bring it back
- put the controller on charge
- change the headlights some other way, if there is one
- switch the Twist off (last, since it ends the run)

### 5. A second client

With another run still going:

```console
$ ./twistcapture -poll 5s | tee -i second.log
```

## What to look for

Lines marked `>` were sent, `<` were received, and `#` are the tool's own notes.

| *question* | *where to look* |
| --- | --- |
| do replies end with `;`? | any `<` line |
| does anything arrive without being asked for? | `<` lines before the first `>` |
| when is `SlaveUpdate` sent? | its place relative to `reqData2`, and before the first `>` |
| are the status fields what we think? | parked and moving summaries, against the web app |
| does `protocol/` understand what it is sent? | `# protocol:` lines |
| is there anything we don't know about? | types in the summary which aren't in [protocol.md](protocol.md) |
| is the firmware older than 1.4.4? | the reply to `VERSION;MASTER;` |
| what does the alarm reply look like with nothing wrong? | the reply to `DRIVE_ALARM;` |
| do the headlights survive a power cycle? | run 3 |
| is 4s of silence long enough to give up after? | `longest silence while polling`, in a normal run |
| what does switching off look like? | the end of `events.log` |
| is it really one client at a time? | `second.log` should say `NOTAVAILABLE`, and the other run should carry on |

## Afterwards

The tool doesn't ask for the serial number or MAC addresses, but look a log over before sharing it (`*.log` is ignored by git).  Whatever the runs settle belongs in `protocol.md` and `faketwist/`, and comes off `TODO.md`.
