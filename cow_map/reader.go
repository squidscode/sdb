package cow_map

type ReadRequest[K comparable, V comparable] struct {
    Key K; 
    ValueTx chan<- V;
    SuccessTx chan<- bool;
}

func (cow *copy_on_write_map[K, V]) spawn_reader(
    requests_rx <-chan ReadRequest[K, V],
) {
    go func() {
        for input := range requests_rx {
            key, value_tx, success_tx := input.Key, input.ValueTx, input.SuccessTx
            v, ok := cow.map1[key]
            if !cow.using_1 {
                v, ok = cow.map2[key]
            }
            value_tx <- v
            success_tx <- ok
        }
    }()
}
