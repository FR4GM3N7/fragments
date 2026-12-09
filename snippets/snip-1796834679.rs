fn main() {
    let mut buffer1 = vec![0; 1024];
    let mut buffer2 = vec![0; 1024];
    let mut cache = vec![None; 1024];

    // Double buffering
    buffer1.swap_with_slice(&mut buffer2);

    // Caching
    cache[0] = Some(buffer1[0]);

    // Clearing
    buffer1.clear();
    buffer2.clear();
    cache.clear();
}