use std::io;

use tokio::net::TcpStream;

pub(crate) async fn connect(address: &str) -> io::Result<TcpStream> {
    let tcp = TcpStream::connect(address).await?;
    tcp.set_nodelay(true)?;
    Ok(tcp)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    #[ignore = "real-infra: connects on the loopback"]
    async fn a_small_message_waits_for_no_answer_to_the_one_before_it() {
        let listener = tokio::net::TcpListener::bind(("127.0.0.1", 0))
            .await
            .unwrap();
        let address = listener.local_addr().unwrap().to_string();
        assert!(connect(&address).await.unwrap().nodelay().unwrap());
    }
}
