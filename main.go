package main

import (
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

func main() {
	checkEnv()

	err := godotenv.Load(".env")
	if err != nil {
		log.Fatalf("Error loading .env file: %s", err)
	}
	lsnr, err := net.Listen("tcp", os.Getenv("ADDRESS"))
	if err != nil {
		log.Fatalf("Error listening to network: %s", err)
	}
	defer lsnr.Close()

	for {
		conn, err := lsnr.Accept()
		if err != nil {
			log.Fatalf("Error awaiting connection: %s", err)
		}
		strChan := captureEvent(conn) // conn implements io...
		for s := range strChan {
			cleaned := strings.ReplaceAll(s, "\n", "")
			str := strings.ReplaceAll(cleaned, "\r", "")
			fmt.Println("Received event:", str)
			parts := strings.Split(str, ",")
			if len(parts) < 4 || len(parts) > 5 {
				fmt.Println("ignoring event (invalid format")
				continue
			}
			killer := parts[0]
			victim := parts[1]
			weapon := parts[2]
			health, err := strconv.Atoi(strings.TrimSpace(parts[3]))
			if err != nil {
				fmt.Printf("ignoring event (health parsing error: %s)\n", err)
				fmt.Printf("health: %d, parts[3]: %s\n", health, parts[3])
				continue
			}
			if health < 1 || health > 100 {
				fmt.Println("ignoring event (health out of range)")
				continue
			}
			v_or_k := rand.Intn(2)
			protag := ""
			msg := ""
			if len(parts) == 5 {
				if parts[4] != "ai" {
					fmt.Println("ignoring event (invalid format")
					continue
				}
				event := ""
				if v_or_k == 0 {
					protag = victim
					event = fmt.Sprintf("You were killed by %s with the %s (%s's remaining health: %d%%)", killer, weapon, killer, health)
				} else {
					protag = killer
					event = fmt.Sprintf("You killed %s with the %s (Your remaining health: %d%%)", killer, weapon, health)
				}
				msg, err = ai_response(event)
				if err != nil {
					fmt.Println("Error generating ai response:", err)
					continue
				}
			} else {
				event := ""
				if v_or_k == 0 {
					protag = victim
					event = "bot killed"
				} else {
					protag = killer
					event = "bot gets kill"
				}
				msg, err = premade_response(event, health)
				if err != nil {
					fmt.Println("Error fetching premade response:", err)
					continue
				}
			}
			fmt.Printf("%s: %s\n", protag, msg)
		}
	}
}

func checkEnv() {
	f, err := os.OpenFile(".env", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		if !os.IsExist(err) {
			log.Fatal("Error creating .env file:", err)
		}
		return
	}
	defer f.Close()
	_, err = f.WriteString("LLM_API_KEY=\"\"\nLLM_MODEL=\"\"\nADDRESS=\":42069\"")
	if err != nil {
		log.Fatal("Error writing to .env file:", err)
	}
}

func captureEvent(conn io.ReadCloser) <-chan string {
	strChan := make(chan string)
	go func() {
		defer conn.Close()
		defer close(strChan)
		for {
			event := make([]byte, 64)
			n, err := conn.Read(event)
			if err != nil {
				return
			}
			strChan <- string(event[:n])
		}
	}()
	return strChan
}
