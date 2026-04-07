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
            v, ok := cow.map1[key]
            if !cow.using1 {
                v, ok = cow.map2[key]
            }
            valueTx <- v
            successTx <- ok
        }
    }()
}
