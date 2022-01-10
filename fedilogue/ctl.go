package main

import (
	"encoding/binary"
	"encoding/json"
	"io"
	"net"

	"gitlab.com/khanzf/fedilogue/shared"
)

func startctl() {
	logInfo("Starting ctl listener on 127.0.0.1:5555")
	l, err := net.Listen("tcp", "127.0.0.1:5555")
	if err != nil {
		logFatal.Fatal("Unable to start listener:", err)
	}
	defer l.Close()

	commandClient := make(chan net.Conn)

	go func(l net.Listener) {
		for {
			c, err := l.Accept()
			if err != nil {
				logFatal.Fatal("Error on accept", err)
			}
			commandClient <- c
		}
	}(l)

	for {
		c := <-commandClient // New client connection
		go handleClient(c)
	}

}

func handleClient(commandClient net.Conn) {
	defer commandClient.Close()
	sizebyte := make([]byte, 4)
	var commandmap shared.CommandMap
	var responseback shared.ResponseBack
	n, err := io.ReadFull(commandClient, sizebyte)
	if err != nil {
		logFatal.Fatal("Read error: ", err)
		return
	}
	if n != 4 {
		logFatal.Fatal("Did not read 4 bytes, failure.")
		return
	}
	jsonsize := int(binary.LittleEndian.Uint32(sizebyte))
	jsonbyte := make([]byte, jsonsize)
	n, err = io.ReadFull(commandClient, jsonbyte)
	if err != nil {
		logFatal.Fatal("Unable to unmarshal")
	}
	if n != jsonsize {
		logFatal.Fatal("Failed to read json size of ", n)
	}

	err = json.Unmarshal(jsonbyte, &commandmap)
	if err != nil {
		logFatal.Fatal("Unable to unmarshal")
	}

	switch commandmap.Type {
	case "status":
		responseback.Message = "Ok"
	case "add":
		logConn("Manually added instance: " + commandmap.Endpoint)
		//ri_mutex.Lock()
		_, exists := GetRunner(commandmap.Endpoint)
		if exists == true {
			logConn("Already exists: " + commandmap.Endpoint)
			responseback.Message = "Exists: " + commandmap.Endpoint
		} else {
			responseback.Message = "Adding: " + commandmap.Endpoint
			ri_mutex.Lock()
			go StartInstance(commandmap.Endpoint)
			ri_mutex.Unlock()
		}
		//ri_mutex.Unlock()
	case "follow":
		logInfo("Follow handling...")
		responseback.Message = "Trying to follow " + commandmap.Endpoint
		go followInbox(commandmap.Endpoint)
	case "suspend":
		logFatal.Fatal("Suspend")
	case "resume":
		logFatal.Fatal("Resume")
	default:
		logFatal.Fatal("Something else")
	}

	responseback.Type = "status"
	responseback.RunningInstances = runninginstances

	ri_mutex.Lock()
	responsebytes, err := json.Marshal(responseback)
	ri_mutex.Unlock()
	if err != nil {
		logFatal.Fatal(err)
	}

	n = len(responsebytes)
	binary.LittleEndian.PutUint32(sizebyte, uint32(n))

	_, err = commandClient.Write(sizebyte)
	if err != nil {
		logFatal.Fatal("Error on write:", err)
	}

	ri_mutex.Lock()
	responsebyte, err := json.Marshal(responseback)
	ri_mutex.Unlock()
	if err != nil {
		logFatal.Fatal("Error response back: ", err)
	}

	_, err = commandClient.Write(responsebyte)
	if err != nil {
		logFatal.Fatal("Error on write:", err)
	}
}
