package main

import (
	"fmt"
	"log"

	"github.com/alecthomas/repr"
	"github.com/fi-ts/colevi"
	_ "k8s.io/client-go/plugin/pkg/client/auth"
)

func Main() error {
	c, err := getClient()
	if err != nil {
		return err
	}

	ns, err := getDefaultNamespace()
	if err != nil {
		return err
	}

	master, err := getMaster(c, ns)
	if err != nil {
		return err
	}

	kp := NewKubepipe(c, master, "postgres", ns, "")
	kp.SetCmd([]string{"patronictl", "list"})

	rc := colevi.NewRunCollector().
		WithPipe(kp).
		WithCode(`patronictl list`).
		WithTimeout(10).
		WithData(
			colevi.NewCollectorData().
				WithName(`patronictl`).
				WithResultStrings("Erfüllt", "Verfehlt", "Nicht-Anwendbar").
				WithTitle(`patronictl`))

	run := colevi.NewRunner().
		WithCollectors([]colevi.Collector{rc}).
		WithResultStrings("Erfüllt", "Verfehlt")

	run.Execute()

	for _, col := range run.Collectors {
		fmt.Println(col.GetName())
		fmt.Println(col.GetOutput())
		fmt.Println(col.GetError())
	}

	repr.Println(run.Result())

	return nil
}

func main() {
	if err := Main(); err != nil {
		log.Fatal(err)
	}
}
