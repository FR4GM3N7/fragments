fn main() {
    let mut buffer1 = vec![0; 1024];
    let mut buffer2 = vec![0; 1024];
    let mut cache = vec![0; 1024];

    // Example usage
    let data = vec![1; 1024];
    buffer1.copy_from_slice(&data);
    cache.copy_from_slice(&buffer1);

    // Swap buffers
    std::mem::swap(&mut buffer1, &mut buffer2);

    // Clear cache
    cache.clear();
}