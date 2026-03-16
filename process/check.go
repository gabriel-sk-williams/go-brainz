package process

import "log"

func checkFatal(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func check(err error) {
	if err != nil {
		log.Println("Error:", err)
	}
}
