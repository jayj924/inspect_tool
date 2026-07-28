package main

import (
	"context"
	"time"

	"net"

	"golang.org/x/crypto/ssh"
)

func inspectserver(ctx context.Context, servers server, thresholds Thresholds) inspectResutls {
	start := time.Now()
	result := inspectResutls{
		ServerName: servers.Name,
	}

	config := &ssh.ClientConfig{
		User: servers.User,
		Auth: []ssh.AuthMethod{
			ssh.Password(servers.Password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}
	conn, err := net.DialTimeout(
		"tcp",
		servers.Ip,
		10*time.Second,
	)
	if err != nil {
		result.Error = err.Error()
		result.duration = time.Since(start)
		return result
	}
	sshconn, chans, reps, err := ssh.NewClientConn(
		conn,
		servers.Ip,
		config,
	)
	if err != nil {
		result.Error = err.Error()
		result.duration = time.Since(start)
		return result
	}
	client := ssh.NewClient(
		sshconn,
		chans,
		reps,
	)
	defer client.Close()
	hostname, err := runcommand(ctx, client, "hostname")
	if err != nil {
		result.Error = err.Error()
		return result
	}
	result.hostName = hostname
	uptime, err := runcommand(ctx, client, "uptime")
	if err != nil {
		result.Error = err.Error()
		return result
	}
	result.Uptime = uptime
	disk, err := runcommand(ctx, client, "df -P /")
	if err != nil {
		result.Error = err.Error()
		return result
	}
	diskprecent, err := parserdisk(disk)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	result.Disk = diskprecent

	free, err := runcommand(ctx, client, "free -m")
	if err != nil {
		result.Error = err.Error()
		return result
	}
	momerypercent, err := ParserMemory(free)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	result.memory = momerypercent

	cpuoutput, err := runcommand(ctx, client, "LC_ALL=c top -bn2 -d 1 | grep 'Cpu(s)' | tail -n 1")
	if err != nil {
		result.Error = err.Error()
		return result
	}
	usagecpu, err := parsercpu(cpuoutput)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	result.CPU = usagecpu

	result.health, result.issues = health(result, thresholds)
	result.duration = time.Since(start)

	return result

}
