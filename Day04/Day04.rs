use std::fs;

fn main() {
    let input = read_input();

    let lines: Vec<&[u8]> = input
        .lines()
        .map(|line| line.as_bytes())
        .collect();

    let code = b"rgb";
    let mut count = 1;
    for line in &lines {
        if test(line, code) {
            println!("{:?}ok {:?}", line, count);
        }
        count += 1;
    }
}

fn test(barcode: &[u8], code: &[u8]) -> bool {
    for i in 0..barcode.len() {
        let c1 = barcode[i];
        if c1 == '?' as u8 {
            continue;
        }
        let c2 = code[i % code.len()];
        if c1 != c2 {
            return false;
        }
    }
    return true;
}

fn read_input() -> String {
    fs::read_to_string("input")
        .expect("Failed to read input")
}