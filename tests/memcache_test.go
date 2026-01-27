package tests

import (
	"fmt"
	"net"
	"strings"
	"testing"
)

const _PORT = 11211

/*
<command name> <key> <flags> <exptime> <byte count> [noreply]\r\n
<data block>\r\n
*/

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

func add_val() string {
	conn, err := net.Dial("tcp", fmt.Sprintf("localhost:%d", _PORT))
	if err != nil {
		fmt.Println(err)
		return "ERROR"
	}
	var msg_val = "test set"
	var MESSAGE = fmt.Sprintf("SET key1 0 0 %d\r\n%s\r\n", len(msg_val), msg_val)

	// Send some data to the server
	_, err = conn.Write([]byte(MESSAGE))
	if err != nil {
		fmt.Println(err)
		return "ERROR"
	}

	var buffer []byte = make([]byte, 1024)
	n, err := conn.Read(buffer)
	//eval read buffer output
	var val = string(buffer[:n])
	fmt.Println(val)

	conn.Close()

	return msg_val
}

func add_int() string {
	conn, err := net.Dial("tcp", fmt.Sprintf("localhost:%d", _PORT))
	if err != nil {
		fmt.Println(err)
		return "ERROR"
	}
	var msg_val = "1"
	var MESSAGE = fmt.Sprintf("SET key1 0 0 %d\r\n%s\r\n", len(msg_val), msg_val)

	// Send some data to the server
	_, err = conn.Write([]byte(MESSAGE))
	if err != nil {
		fmt.Println(err)
		return "ERROR"
	}
	var buffer []byte = make([]byte, 1024)
	n, err := conn.Read(buffer)
	//eval read buffer output
	var val = string(buffer[:n])
	fmt.Println(val)

	conn.Close()

	return msg_val
}

func Test_memcache_up(t *testing.T) {
	conn, err := net.Dial("tcp", fmt.Sprintf("localhost:%d", _PORT))
	if err != nil {
		fmt.Println(err)
		t.Error(err)
		return
	}

	add_val()

	var MESSAGE = fmt.Sprintf("GET key1 0 0\r\n")

	// Send some data to the server
	_, err = conn.Write([]byte(MESSAGE))
	if err != nil {
		fmt.Println(err)
		t.Error(err)
		return
	}

	var buffer []byte = make([]byte, 1024)
	n, err := conn.Read(buffer)
	//eval read buffer output
	var val = string(buffer[:n])
	fmt.Println(val)
	//check val
	if !strings.HasPrefix(val, "VALUE") {
		t.Error("Invalid Response")
	}

	// Close the connection
	conn.Close()
}

func Test_memcache_set(t *testing.T) {
	conn, err := net.Dial("tcp", fmt.Sprintf("localhost:%d", _PORT))
	if err != nil {
		fmt.Println(err)
		t.Error(err)
		return
	}

	add_val()

	var msg_val = "test set"
	var MESSAGE = fmt.Sprintf("SET key1 0 0 %d\r\n%s\r\n", len(msg_val), msg_val)

	// Send some data to the server
	_, err = conn.Write([]byte(MESSAGE))
	if err != nil {
		fmt.Println(err)
		t.Error(err)
		return
	}

	var buffer []byte = make([]byte, 1024)
	n, err := conn.Read(buffer)
	//eval read buffer output
	var val = string(buffer[:n])

	//check val
	if !strings.HasPrefix(val, "STORED") {
		t.Error("Invalid Response")
	}

	// Close the connection
	conn.Close()
}

func Test_memcache_get(t *testing.T) {
	conn, err := net.Dial("tcp", fmt.Sprintf("localhost:%d", _PORT))
	if err != nil {
		fmt.Println(err)
		t.Error(err)
		return
	}

	add_val()

	var MESSAGE = fmt.Sprintf("GET key1 0 0\r\n")

	// Send some data to the server
	_, err = conn.Write([]byte(MESSAGE))
	if err != nil {
		fmt.Println(err)
		t.Error(err)
		return
	}

	var buffer []byte = make([]byte, 1024)
	n, err := conn.Read(buffer)
	var val = string(buffer[:n])

	//check val
	//check val
	if !strings.HasPrefix(val, "VALUE") {
		t.Error("Invalid Response")
	}

	// Close the connection
	conn.Close()
}

func Test_memcache_increment(t *testing.T) {
	conn, err := net.Dial("tcp", fmt.Sprintf("localhost:%d", _PORT))
	if err != nil {
		fmt.Println(err)
		t.Error(err)
		return
	}

	add_int()

	var MESSAGE = fmt.Sprintf("INCREMENT key1 0 0\r\n")

	// Send some data to the server
	_, err = conn.Write([]byte(MESSAGE))
	if err != nil {
		fmt.Println(err)
		t.Error(err)
		return
	}

	var buffer []byte = make([]byte, 1024)
	n, err := conn.Read(buffer)
	var val = string(buffer[:n])

	//check val
	if !strings.HasPrefix(val, "VALUE") && !strings.Contains(val, "false") {
		t.Error("Invalid Response")
	}

	// Close the connection
	conn.Close()
}

func Test_memcache_decrement(t *testing.T) {
	conn, err := net.Dial("tcp", fmt.Sprintf("localhost:%d", _PORT))
	if err != nil {
		fmt.Println(err)
		t.Error(err)
		return
	}

	add_int()

	var MESSAGE = fmt.Sprintf("DECREMENT key1 0 0\r\n")

	// Send some data to the server
	_, err = conn.Write([]byte(MESSAGE))
	if err != nil {
		fmt.Println(err)
		t.Error(err)
		return
	}

	var buffer []byte = make([]byte, 1024)
	n, err := conn.Read(buffer)
	var val = string(buffer[:n])

	//check val
	if !strings.HasPrefix(val, "VALUE") && !strings.Contains(val, "false") {
		t.Error("Invalid Response")
	}

	// Close the connection
	conn.Close()
}

func Test_memcache_append(t *testing.T) {
	conn, err := net.Dial("tcp", fmt.Sprintf("localhost:%d", _PORT))
	if err != nil {
		fmt.Println(err)
		t.Error(err)
		return
	}
	add_val()

	var msg_val = "Hello World"
	var MESSAGE = fmt.Sprintf("APPEND key1 0 0 %d\r\n%s\r\n", len(msg_val), msg_val)

	// Send some data to the server
	_, err = conn.Write([]byte(MESSAGE))
	if err != nil {
		fmt.Println(err)
		t.Error(err)
		return
	}

	var buffer []byte = make([]byte, 1024)
	n, err := conn.Read(buffer)
	var val = string(buffer[:n])
	fmt.Println(val)
	//check val
	if !strings.HasPrefix(val, "STORED") && !strings.HasPrefix(val, "NOT_STORED") {
		t.Error("Invalid Response")
	}

	// Close the connection
	conn.Close()
}

func Test_memcache_prepend(t *testing.T) {
	conn, err := net.Dial("tcp", fmt.Sprintf("localhost:%d", _PORT))
	if err != nil {
		fmt.Println(err)
		t.Error(err)
		return
	}

	add_val()

	var msg_val = "test_prepend"
	var MESSAGE = fmt.Sprintf("PREPEND key1 0 0 %d\r\n%s\r\n", len(msg_val), msg_val)

	// Send some data to the server
	_, err = conn.Write([]byte(MESSAGE))
	if err != nil {
		fmt.Println(err)
		t.Error(err)
		return
	}

	var buffer []byte = make([]byte, 1024)
	n, err := conn.Read(buffer)
	var val = string(buffer[:n])

	//check val
	fmt.Println(val)
	if !strings.HasPrefix(val, "STORED") && !strings.HasPrefix(val, "NOT_STORED") {
		t.Error("Invalid Response")
	}

	// Close the connection
	conn.Close()
}

func Test_memcache_add(t *testing.T) {
	conn, err := net.Dial("tcp", fmt.Sprintf("localhost:%d", _PORT))
	if err != nil {
		fmt.Println(err)
		t.Error(err)
		return
	}

	add_val()

	var msg_val = "test_add"
	var MESSAGE = fmt.Sprintf("ADD key2 0 0 %d\r\n%s\r\n", len(msg_val), msg_val)

	// Send some data to the server
	_, err = conn.Write([]byte(MESSAGE))
	if err != nil {
		fmt.Println(err)
		t.Error(err)
		return
	}

	var buffer []byte = make([]byte, 1024)
	n, err := conn.Read(buffer)
	var val = string(buffer[:n])

	//check val
	fmt.Println(val)
	if !strings.Contains(val, "STORED") && !strings.Contains(val, "NOT_STORED") {
		t.Error("Invalid Response")
	}

	// Close the connection
	conn.Close()
}

func Test_memcache_replace(t *testing.T) {
	conn, err := net.Dial("tcp", fmt.Sprintf("localhost:%d", _PORT))
	if err != nil {
		fmt.Println(err)
		t.Error(err)
		return
	}

	//insert
	add_val()

	var msg_val = "test replace"
	var MESSAGE = fmt.Sprintf("REPLACE key3 0 0 %d\r\n%s\r\n", len(msg_val), msg_val)

	// Send some data to the server
	_, err = conn.Write([]byte(MESSAGE))
	if err != nil {
		fmt.Println(err)
		t.Error(err)
		return
	}

	var buffer []byte = make([]byte, 1024)
	n, err := conn.Read(buffer)
	var val = string(buffer[:n])

	//check val
	if !strings.HasPrefix(val, "NOT_STORED") && !strings.HasPrefix(val, "STORED") {
		t.Error("Invalid Response")
	}

	// Close the connection
	conn.Close()
}

func Test_memcache_delete(t *testing.T) {
	conn, err := net.Dial("tcp", fmt.Sprintf("localhost:%d", _PORT))
	if err != nil {
		fmt.Println(err)
		t.Error(err)
		return
	}

	add_val()

	var MESSAGE = fmt.Sprintf("DELETE key1 0 0\r\n")

	// Send some data to the server
	_, err = conn.Write([]byte(MESSAGE))
	if err != nil {
		fmt.Println(err)
		t.Error(err)
		return
	}

	var buffer []byte = make([]byte, 1024)
	n, err := conn.Read(buffer)
	var val = string(buffer[:n])

	//check val
	if strings.HasPrefix(val, "DELETED") && strings.HasPrefix(val, "NOT_FOUND") {
		t.Error("Invalid Response")
	}

	// Close the connection
	conn.Close()
}
