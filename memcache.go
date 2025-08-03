package main

import (
	"fmt"
	"net"
	"time"
)

type MemcacheClient struct {
	conn net.Conn
}

func NewMemcacheClient(addr string) (*MemcacheClient, error) {
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return nil, err
	}
	return &MemcacheClient{conn: conn}, nil
}

func (mc *MemcacheClient) Set(key string, value []byte) error {
	// Simple memcache set command
	cmd := fmt.Sprintf("set %s 0 0 %d\r\n", key, len(value))
	_, err := mc.conn.Write([]byte(cmd))
	if err != nil {
		return err
	}

	_, err = mc.conn.Write(value)
	if err != nil {
		return err
	}

	_, err = mc.conn.Write([]byte("\r\n"))
	if err != nil {
		return err
	}

	buf := make([]byte, 1024)
	n, err := mc.conn.Read(buf)
	if err != nil {
		return err
	}

	response := string(buf[:n])
	if response != "STORED\r\n" {
		return fmt.Errorf("memcache error: %s", response)
	}

	return nil
}

func (mc *MemcacheClient) Close() error {
	return mc.conn.Close()
}
