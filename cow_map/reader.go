package cow_map

type ReadRequest[K comparable, V comparable] struct {
    Key K; 
    ValueTx chan<- V;
    SuccessTx chan<- bool;
}

func (cow *copyOnWriteMap[K, V]) spawnReader(
    requestsRx <-chan ReadRequest[K, V],
) {
    go func() {
        for input := range requestsRx {
            key, valueTx, successTx := input.Key, input.ValueTx, input.SuccessTx
            v, ok := (*cow.mapPtr.Load())[key]
            valueTx <- v
            successTx <- ok
        }
    }()
}
