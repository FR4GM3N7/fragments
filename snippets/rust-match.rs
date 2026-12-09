use std::fmt;

enum IngressPacket {
    Heartbeat { timestamp: u64, node_id: u16 },
    TelemetryPayload { size: usize, checksum: [u8; 32] },
    FaultBeacon { code: u32, message: String },
}

fn process_packet(packet: IngressPacket) -> Result<(), &'static str> {
    match packet {
        IngressPacket::Heartbeat { timestamp, node_id } => {
            println!("[BEACON] Node #{node_id} alive at epoch {timestamp}");
            Ok(())
        }
        IngressPacket::TelemetryPayload { size, checksum } => {
            if size > 65_536 { return Err("Ingress frame exceeded 64KB MTU"); }
            println!("[INGRESS] Stream validated: {} bytes, digest: {:02x?}", size, &checksum[0..4]);
            Ok(())
        }
        IngressPacket::FaultBeacon { code, message } => {
            eprintln!("[FAULT CRITICAL] Code 0x{code:X}: {message}");
            Err("System fault acknowledged")
        }
    }
}

fn main() {
    let packet = IngressPacket::Heartbeat { timestamp: 1633072800, node_id: 1 };
    process_packet(packet).unwrap();
}