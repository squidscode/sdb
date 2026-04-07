package main

import "fmt"

import CowMap "stupid-database/cow_map"

func main() {
    writeTx, readTx := CowMap.New[int, string](20, 10)

    suc := make(chan bool, 1)
    writeTx <- CowMap.WriteRequest[int, string]{
        Key: 10,
        Value: "Hello World!",
        SuccessTx: suc,
    }

    <-suc

    out := make(chan string, 1)
    readTx <- CowMap.ReadRequest[int, string]{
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
