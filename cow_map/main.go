package cow_map

import "sync/atomic"

type copyOnWriteMap[K comparable, V comparable] struct {
    mapPtr atomic.Pointer[map[K]V];
    map1 map[K]V;
    map2 map[K]V;
    using1 bool;
}

func New[K comparable, V comparable](writer_buffer int, n_readers int) (
    WriteTx chan<- WriteRequest[K, V],
    ReadTx chan<- ReadRequest[K, V],
) {
    map1 := make(map[K]V)
    map2 := make(map[K]V)
    cow := copyOnWriteMap[K, V]{
        mapPtr: atomic.Pointer[map[K]V]{},
        map1: map1,
        map2: map2,
        using1: true,
    }
    cow.mapPtr.Store(&cow.map1)

    // spawn a single writer
    writeTx := cow.spawnWriter(writer_buffer)

    // spawn readers
    readChannel := make(chan ReadRequest[K, V])
    for range n_readers {
        cow.spawnReader(readChannel)
    }

    return writeTx, readChannel
}
