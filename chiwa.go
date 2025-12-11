package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const (
	green = "\033[32m"
	yellow = "\033[33m"
	blue = "\033[34m"
	red = "\033[31m"
	reset = "\033[0m"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println(blue + "Windows VM Installer" + reset)

	ensureDocker(reader)
	ensureUFW()

	for {
		fmt.Println()
		fmt.Println(yellow + "Menu:" + reset)
		fmt.Println("1. List Windows VM")
		fmt.Println("2. Create new Windows VM")
		fmt.Println("3. Modify WebView port / block webview")
		fmt.Println("4. Exit")
		fmt.Print("Choose: ")

		choice := readLine(reader)

		switch choice {
		case "1":
			listContainers()
		case "2":
			createVM(reader)
		case "3":
			modifyWebView(reader)
		case "4":
			return
		default:
			fmt.Println(red + "Invalid choice" + reset)
		}
	}
}

func ensureDocker(reader *bufio.Reader) {
	if exec.Command("docker", "--version").Run() == nil {
		return
	}
	fmt.Println(red + "Docker not found" + reset)
	if !yesNo(reader, "Install Docker? (y/n): ") {
		os.Exit(1)
	}
	exec.Command("sh", "-c", "curl -fsSL https://get.docker.com -o get.sh").Run()
	exec.Command("sh", "get.sh").Run()
	os.Remove("get.sh")
}

func ensureUFW() {
	if exec.Command("ufw", "--version").Run() != nil {
		exec.Command("apt-get", "update").Run()
		exec.Command("apt-get", "install", "-y", "ufw").Run()
	}
	exec.Command("ufw", "allow", "22/tcp").Run()
	exec.Command("ufw", "--force", "enable").Run()
}

func listContainers() {
	out, _ := exec.Command("docker", "ps", "-a", "--format", "{{.Names}}\t{{.Status}}\t{{.Ports}}").Output()
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	fmt.Println(blue + "Windows VM Containers:" + reset)
	for _, line := range lines {
		if strings.Contains(line, "dockurr/windows") {
			fmt.Println("  " + line)
		}
	}
}

func createVM(reader *bufio.Reader) {
	fmt.Println(green + "Create New Windows VM" + reset)

	name := readDefault(reader, "Container name [windows]: ", "windows")
	version := readDefault(reader, "VERSION [11]: ", "11")
	username := readDefault(reader, "Username [docker]: ", "docker")
	password := readDefault(reader, "Password [admin]: ", "admin")
	ram := readDefault(reader, "RAM_SIZE [4G]: ", "4G")
	cpu := readDefault(reader, "CPU_CORES [2]: ", "2")
	disk := readDefault(reader, "DISK_SIZE [64G]: ", "64G")
	lang := readDefault(reader, "LANGUAGE [English]: ", "English")

	defaultPath := "/var/lib/" + name
	volume := readDefault(reader, "Volume path ["+defaultPath+"]: ", defaultPath)
	os.MkdirAll(volume, 0755)

	openWebView := yesNo(reader, "Enable WebView? (y/n): ")
	var webPort string
	if openWebView {
		webPort = readPort(reader, "WebView port [8006]: ", 8006)
	}

	openRDP := yesNo(reader, "Enable RDP? (y/n): ")
	var rdpPort string
	if openRDP {
		rdpPort = readPort(reader, "RDP port [3389]: ", 3389)
	}

	args := []string{
		"run", "-d",
		"--name", name,
		"--restart", "always",
		"--device", "/dev/kvm",
		"--device", "/dev/net/tun",
		"--cap-add", "NET_ADMIN",
		"-e", "VERSION=" + version,
		"-e", "USERNAME=" + username,
		"-e", "PASSWORD=" + password,
		"-e", "RAM_SIZE=" + ram,
		"-e", "CPU_CORES=" + cpu,
		"-e", "DISK_SIZE=" + disk,
		"-e", "LANGUAGE=" + lang,
		"-v", volume + ":/storage",
	}

	if openWebView {
		args = append(args, "-p", webPort+":8006")
		exec.Command("ufw", "allow", webPort).Run()
	}

	if openRDP {
		args = append(args, "-p", rdpPort+":3389/tcp")
		exec.Command("ufw", "allow", rdpPort).Run()
	}

	args = append(args, "dockurr/windows")

	cmd := exec.Command("docker", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()

	fmt.Println()
	if openWebView {
		ip := getLocalIP()
		fmt.Println(green + "WebView URL: http://" + ip + ":" + webPort + reset)
	}
}

func modifyWebView(reader *bufio.Reader) {
	fmt.Print("Container name: ")
	name := readLine(reader)
	if name == "" {
		return
	}

	enable := yesNo(reader, "Enable WebView? (y/n): ")

	out, _ := exec.Command("docker", "inspect", "-f", "{{.HostConfig.Binds}}", name).Output()
	volume := extractVolume(strings.TrimSpace(string(out)))

	exec.Command("docker", "rm", "-f", name).Run()

	var port string
	if enable {
		port = readPort(reader, "WebView port [8006]: ", 8006)
		exec.Command("ufw", "allow", port).Run()
	} else {
		exec.Command("ufw", "delete", "allow", "8006").Run()
	}

	args := []string{
		"run", "-d", "--name", name,
		"--restart", "always",
		"--device", "/dev/kvm",
		"--device", "/dev/net/tun",
		"--cap-add", "NET_ADMIN",
		"-v", volume + ":/storage",
		"-e", "VERSION=11",
	}

	if enable {
		args = append(args, "-p", port+":8006")
	}

	args = append(args, "dockurr/windows")
	exec.Command("docker", args...).Run()

	if enable {
		ip := getLocalIP()
		fmt.Println(green + "WebView URL: http://" + ip + ":" + port + reset)
	}
}

func extractVolume(v string) string {
	v = strings.Trim(v, "[]")
	parts := strings.Split(v, ":")
	return parts[0]
}

func readLine(r *bufio.Reader) string {
	t, _ := r.ReadString('\n')
	return strings.TrimSpace(t)
}

func readDefault(r *bufio.Reader, prompt, def string) string {
	fmt.Print(prompt)
	in := readLine(r)
	if in == "" {
		return def
	}
	return in
}

func yesNo(r *bufio.Reader, prompt string) bool {
	for {
		fmt.Print(prompt)
		v := strings.ToLower(readLine(r))
		if v == "y" || v == "yes" {
			return true
		}
		if v == "n" || v == "no" {
			return false
		}
	}
}

func readPort(r *bufio.Reader, prompt string, def int) string {
	for {
		s := readDefault(r, prompt, strconv.Itoa(def))
		p, err := strconv.Atoi(s)
		if err != nil {
			continue
		}
		if p < 1 || p > 65535 {
			continue
		}
		return strconv.Itoa(p)
	}
}

func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "localhost"
	}
	for _, a := range addrs {
		ip := a.String()
		if strings.HasPrefix(ip, "192.") || strings.HasPrefix(ip, "10.") || strings.HasPrefix(ip, "172.") {
			return strings.Split(ip, "/")[0]
		}
	}
	return "localhost"
}
