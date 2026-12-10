fn main() {
    let data = vec![1, 2, 3, 4, 5];
    match process_data(&data) {
        Ok(_) => println!("Data processed successfully"),
        Err(e) => println!("Error: {}", e),
    }
}

fn process_data(data: &[i32]) -> Result<(), &'static str> {
    for &item in data {
        if item < 0 {
            return Err("Negative value found");
        }
        // Process item
    }
    Ok(())
}