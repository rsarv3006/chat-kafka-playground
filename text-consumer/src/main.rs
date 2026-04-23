use std::time::Duration;

use kafka::consumer::{Consumer, FetchOffset, GroupOffsetStorage};
use kafka::error::Error as KafkaError;

use crate::intake_processing::Which;

mod intake_processing;

#[tokio::main]
async fn main() {
    tracing_subscriber::fmt::init();

    let broker = "localhost:9092".to_owned();
    let topic = "patient.intake.form.submit".to_owned();
    let group = "my-group".to_owned();

    let args = intake_processing::Args {
        model: None,
        prompt: Some("What is Golang? How is it superior to typescript?".to_string()),
        sample_len: 512,
        tokenizer: None,
        temperature: 0.7,
        top_p: Some(0.8),
        top_k: Some(20),
        seed: 299792458,
        tracing: true,
        split_prompt: false,
        cpu: true,
        repeat_penalty: 1.1,
        repeat_last_n: 64,
        which: Which::W3_0_6b,
    };

    intake_processing::do_the_thing(args);

    if let Err(e) = consume_messages(group, topic, vec![broker]) {
        println!("Failed consuming messages: {}", e);
    }
}

fn consume_messages(group: String, topic: String, brokers: Vec<String>) -> Result<(), KafkaError> {
    let mut con = Consumer::from_hosts(brokers)
        .with_topic(topic)
        .with_group(group)
        .with_fallback_offset(FetchOffset::Earliest)
        .with_offset_storage(Some(GroupOffsetStorage::Kafka))
        .create()?;

    let mut count = 0;

    println!("No messages available right now. Polling again...");
    loop {
        let mss = con.poll()?;
        if mss.is_empty() {
            count += 1;
            if count > 15 {
                println!("No messages available right now. Polling again...");
                count = 0;
            }
            std::thread::sleep(Duration::from_secs(1));
        } else {
            for ms in mss.iter() {
                for m in ms.messages() {
                    let value_str = std::str::from_utf8(m.value)
                        .map(|s| s.to_string())
                        .unwrap_or_else(|_| "Invalid UTF-8 bytes.".to_string());
                    println!(
                        "Topic: {} | Partition: {} | Offset: {} | Value: {}",
                        ms.topic(),
                        ms.partition(),
                        m.offset,
                        value_str
                    );
                }
                let _ = con.consume_messageset(ms);
            }
            con.commit_consumed()?;
        }
    }
}
