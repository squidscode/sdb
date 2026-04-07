package cow_map

import "sync/atomic"

type copy_on_write_map[K comparable, V comparable] struct {
    map_ptr atomic.Pointer[map[K]V];
    map1 map[K]V;
    map2 map[K]V;
    using_1 bool;
}

func New[K comparable, V comparable](writer_buffer int, n_readers int) (
    WriteTx chan<- WriteRequest[K, V],
    ReadTx chan<- ReadRequest[K, V],
) {
    map1 := make(map[K]V)
    map2 := make(map[K]V)
    cow := copy_on_write_map[K, V]{
        map_ptr: atomic.Pointer[map[K]V]{},
        map1: map1,
        map2: map2,
        using_1: true,
    }
    cow.map_ptr.Store(&cow.map1)

    // spawn a single writer
    write_tx := cow.spawn_writer(writer_buffer)

    // spawn readers
    requests_channel := make(chan ReadRequest[K, V])
    for range n_readers {
        cow.spawn_reader(requests_channel)
    }

    return write_tx, requests_channel
}
