package cow_map

type WriteRequest[K comparable, V comparable] struct {
    Key K; 
    Value V; 
    SuccessTx chan<- bool
}

func (cow *copyOnWriteMap[K, V]) spawnWriter(bufferLen int) chan<- WriteRequest[K, V] {
    c := make(chan WriteRequest[K, V], bufferLen)
    go func() {
        for input := range c {
            key, value, successTx := input.Key, input.Value, input.SuccessTx
            upMap := cow.map1
            downMap := cow.map2
            if !cow.using1 {
                upMap = cow.map2
                downMap = cow.map1
            }

            for key, value := range upMap {
                v, ok := downMap[key]
                if !ok || v != value {
                    downMap[key] = upMap[key]
                }
            }

            // TODO: add a flush threshold to block n writers before the 
            //       swap step so that we can increase parallelism
            downMap[key] = value
            cow.mapPtr.Swap(&downMap)
            cow.using1 = !cow.using1

            successTx <- true
        }
    }()
    return c
}
