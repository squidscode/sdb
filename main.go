package main

import "fmt"

import CowMap "stupid-database/cow_map"

func main() {
    write_tx, read_tx := CowMap.New[int, string](20, 10)

    suc := make(chan bool, 1)
    write_tx <- CowMap.WriteRequest[int, string]{
        Key: 10,
        Value: "Hello World!",
        SuccessTx: suc,
    }

    <-suc

    out := make(chan string, 1)
    read_tx <- CowMap.ReadRequest[int, string]{
        Key: 10,
        ValueTx: out,
        SuccessTx: suc,
    }

    if <-suc {
        fmt.Println("found:", <-out)
    } else {
        fmt.Println("not found")
    }
}
