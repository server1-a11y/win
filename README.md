# go-windows

A small CLI utility to deploy **Windows VM containers**
Works on most Linux distributions.

This tool can:

* Install Docker if missing
* Configure firewall rules
* Create Windows VM containers interactively
* Set username, password, RAM, CPU, disk size
* Choose volume path
* Enable/disable WebView
* Enable/disable RDP
* Select custom ports
* Recreate containers when changing port rules

---

## Download (Recommended)

Download a prebuilt binary from Releases:

**Linux (x86_64)**
**Linux (ARM64)**
**Other architectures**

1. Download the binary
2. Make it executable
3. Run it as root

Example:

```
chmod +x go-windows
sudo ./go-windows
```

---

## Build From Source

### Requirements

* Git
* Go 1.22 or newer
* Linux machine

### Install Go (if needed)

**Debian/Ubuntu**

```
sudo apt update
sudo apt install golang
```

**Arch**

```
sudo pacman -S go
```

**RHEL/Fedora**

```
sudo dnf install golang
```

If your distro doesn't ship a recent version, install from:

[https://go.dev/dl/](https://go.dev/dl/)

---

### Clone the repository

If GitHub blocks cloning due to rate limits, generate a personal access token:

1. Go to: [https://github.com/settings/tokens](https://github.com/settings/tokens)
2. Create a classic token
3. Enable repo read access
4. Use this format:

```
git clone https://<token>@github.com/<yourname>/go-windows.git
```

Otherwise:

```
git clone https://github.com/<yourname>/go-windows.git
```

---

### Build

Inside repository directory:

```
go build -o go-windows chiwa.go
```

Then run:

```
sudo ./go-windows
```

---

## Usage Overview

Run the tool and follow the prompts.
You will be asked for:

* VM name
* Windows version
* Username / password
* RAM, CPU, disk size
* Volume path
* WebView port (optional)
* RDP port (optional)

The tool will create or modify the selected Windows VM container.