package cow_map

type WriteRequest[K comparable, V comparable] struct {
    Key K; 
    Value V; 
    SuccessTx chan<- bool
}

func (cow *copy_on_write_map[K, V]) spawn_writer(buffer_len int) chan<- WriteRequest[K, V] {
    c := make(chan WriteRequest[K, V], buffer_len)
    go func() {
        for input := range c {
            key, value, success_tx := input.Key, input.Value, input.SuccessTx
            up_map := cow.map1
            down_map := cow.map2
            if !cow.using_1 {
                up_map = cow.map2
                down_map = cow.map1
            }

            for key, value := range up_map {
                v, ok := down_map[key]
                if !ok || v != value {
                    down_map[key] = up_map[key]
                }
            }

            // TODO: add a flush threshold to block n writers before the 
            //       swap step so that we can increase parallelism
            down_map[key] = value
            cow.map_ptr.Swap(&down_map)
            cow.using_1 = !cow.using_1

            success_tx <- true
        }
    }()
    return c
}
