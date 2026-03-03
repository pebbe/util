package util

import (
	"bytes"
	"fmt"
	"log"
	"runtime"
)

func makeErr(err error, prefix string, msg ...interface{}) string {
	var b bytes.Buffer
	_, filename, lineno, ok := runtime.Caller(2)
	if ok {
		fmt.Fprintf(&b, "%v:%v: %s -- %v", filename, lineno, prefix, err)
	} else {
		fmt.Fprintf(&b, "%s -- %v", prefix, err.Error())
	}
	if len(msg) > 0 {
		b.WriteString(",")
		for _, m := range msg {
			fmt.Fprintf(&b, " %v", m)
		}
	}
	return b.String()
}

func CheckErr(err error, msg ...interface{}) {
	if err != nil {
		log.SetFlags(0)
		log.Fatalln(makeErr(err, "error", msg...))
	}
}

func WarnErr(err error, msg ...interface{}) error {
	if err != nil {
		f := log.Flags()
		log.SetFlags(0)
		log.Println(makeErr(err, "warning", msg...))
		log.SetFlags(f)
	}
	return err
}
