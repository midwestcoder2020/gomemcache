package main

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
)

type MemcacheEntry struct {
	Data_val        string   `json:Data_val`
	Data_collection []string `json:Data_collecion`
	Is_collection   bool     `josn:Is_collecion`
	Is_collect_init bool     `json:Is_collect_init`
}

type SafeData struct {
	mu            sync.Mutex
	memcache_data map[string]MemcacheEntry
}

// var memcache_data map[string]MemcacheEntry = make(map[string]MemcacheEntry)
var wg sync.WaitGroup

const _PORT = 11211

var LISTEN_URL = fmt.Sprintf("localhost:%d", _PORT)

func IsDigit(c byte) bool {
	return (c >= '0' && c <= '9')
}

func IsDigitString(s string) bool {
	var res bool = true
	for _, v := range s {
		if !IsDigit(byte(v)) {
			res = false
			break
		}
	}
	return res
}

func handle_client(conn net.Conn, data *SafeData) {
	defer conn.Close()
	var buffer []byte = make([]byte, 1024)
	for {
		n, err := conn.Read(buffer)
		if err != nil {
			fmt.Println(err)
			return
		}

		////do redis parsing
		var data_string = string(buffer[:n])

		var res = parse_memcache_data(data_string, data)

		conn.Write([]byte(res))
	}

}

func parse_memcache_data(data string, memcache_data *SafeData) string {
	/*
		<command name> <key> <flags> <exptime> <byte count> [noreply]\r\n
		<data block>\r\n
	*/

	var res = ""
	var parts = strings.Split(data, "\r\n")
	fmt.Println(parts)
	fmt.Println(len(parts))
	if len(parts) < 2 {
		return fmt.Sprintf("CLIENT_ERROR: %s", "Invalid command")
	}

	var raw_data = parts[0]
	var data_split = strings.Split(raw_data, " ")
	var cmd = data_split[0]
	var data_key = data_split[1]
	fmt.Println(data_key)
	var val_data = parts[1]
	fmt.Println(val_data)
	fmt.Println(cmd)
	switch cmd {
	case "SET":
		var entry MemcacheEntry
		entry.Data_val = val_data
		entry.Is_collection = false
		memcache_data.memcache_data[data_key] = entry
		return "STORED\r\n"
	case "GET":
		v, ok := memcache_data.memcache_data[data_key]
		if ok {
			return fmt.Sprintf("VALUE %s 0 %d\r\n%s", data_key, len(v.Data_val), v.Data_val)
		} else {
			return "NOT_STORED"
		}
	case "INCREMENT":
		v, ok := memcache_data.memcache_data[data_key]
		if ok {
			if IsDigitString(v.Data_val) {
				var raw_int = v.Data_val
				i, _ := strconv.ParseFloat(raw_int, 64)
				i += 1
				v.Data_val = fmt.Sprintf("%f", i)
				memcache_data.memcache_data[data_key] = v
				return fmt.Sprintf("VALUE %s 0 %d\r\n%s", data_key, len(v.Data_val), v.Data_val)
			}
			return "NOT_STORED\r\n"
		} else {
			return "NOT_STORED\r\n"
		}
	case "DECREMENT":
		v, ok := memcache_data.memcache_data[data_key]
		if ok {
			if IsDigitString(v.Data_val) {
				var raw_int = v.Data_val
				i, _ := strconv.ParseFloat(raw_int, 64)
				i -= 1
				v.Data_val = fmt.Sprintf("%f", i)
				memcache_data.memcache_data[data_key] = v
				return fmt.Sprintf("VALUE %s 0 %d\r\n%s", data_key, len(v.Data_val), v.Data_val)

			}
			return "NOT_STORED\r\n"
		} else {
			return "NOT_STORED\r\n"
		}
	case "DELETE":
		_, ok := memcache_data.memcache_data[data_key]
		if ok {
			delete(memcache_data.memcache_data, data_key)
			return "DELETED\r\n"
		} else {
			return "NOT_FOUND\r\n"
		}
	case "APPEND":
		_, ok := memcache_data.memcache_data[data_key]
		if ok {
			var entry MemcacheEntry
			entry.Data_val += val_data
			entry.Is_collection = false
			memcache_data.memcache_data[data_key] = entry
			return "STORED\r\n"
		} else {
			return "NOT_STORED\r\n"
		}
	case "PREPEND":
		_, ok := memcache_data.memcache_data[data_key]
		if ok {
			var entry MemcacheEntry
			entry.Data_val = val_data + entry.Data_val
			entry.Is_collection = false
			memcache_data.memcache_data[data_key] = entry
			return "STORED\r\n"
		} else {
			return "NOT_STORED\r\n"
		}
	case "ADD":
		_, ok := memcache_data.memcache_data[data_key]
		if ok {
			var entry MemcacheEntry
			entry.Data_val = val_data
			entry.Is_collection = false
			memcache_data.memcache_data[data_key] = entry
			return "NOT_STORED\r\n"
		} else {
			return "STORED\r\n"
		}
	case "REPLACE":
		_, ok := memcache_data.memcache_data[data_key]
		if !ok {
			var entry MemcacheEntry
			entry.Data_val = val_data
			entry.Is_collection = false
			memcache_data.memcache_data[data_key] = entry
			return "NOT_STORED\r\n"
		} else {
			return "STORED\r\n"
		}
	default:
		return res
	}

	return res
}

func main() {

	//load on start up
	var memcache_data = SafeData{memcache_data: make(map[string]MemcacheEntry)}

	listener, err := net.Listen("tcp", LISTEN_URL)

	if err != nil {
		fmt.Println(err)
		return
	}

	defer listener.Close()

	fmt.Printf("Listenin' on port %d\n", _PORT)

	for {
		conn, err := listener.Accept()
		fmt.Printf("got connection at %s\n", conn.RemoteAddr())

		if err != nil {
			fmt.Println(err)
			continue
		}

		go handle_client(conn, &memcache_data)
	}
}
