use json_e::render;
use serde_json::json;
use std::hint::black_box;
use std::time::Instant;

fn main() {
    let context = json!({"name": "Alice"});
    let cases = [
        ("short plain", json!("Hello world"), 50_000),
        ("long plain", json!("Hello world ".repeat(512)), 30_000),
        ("currency", json!("Pay $10 or $20. ".repeat(64)), 20_000),
        ("escaped", json!("Hello $${name}! ".repeat(32)), 20_000),
        ("single", json!("Hello ${name}!"), 30_000),
        (
            "multiple",
            json!("${name} owes ${2 + 3} to ${name}"),
            10_000,
        ),
        ("plain array", json!(vec!["Hello world"; 128]), 2_000),
    ];

    for (label, template, iterations) in cases.iter() {
        let run = || {
            black_box(render(black_box(template), black_box(&context)).unwrap());
        };
        run();
        let mut samples = [0; 9];
        for sample in &mut samples {
            let start = Instant::now();
            for _ in 0..*iterations {
                run();
            }
            *sample = start.elapsed().as_nanos() / *iterations as u128;
        }
        samples.sort_unstable();
        println!("{label}: {} ns/render (median)", samples[4]);
    }
}
