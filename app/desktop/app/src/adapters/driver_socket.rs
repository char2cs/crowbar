use std::io;
use std::os::unix::net::{UnixListener, UnixStream};
use std::path::Path;
use std::thread;

pub(crate) fn listen(
    path: &Path,
    on_client: impl Fn(UnixStream) + Send + 'static,
) -> io::Result<()> {
    match std::fs::remove_file(path) {
        Err(error) if error.kind() != io::ErrorKind::NotFound => return Err(error),
        _ => {},
    }
    let listener = UnixListener::bind(path)?;
    thread::Builder::new()
        .name("driver-accept".into())
        .spawn(move || accept(&listener, on_client))?;
    Ok(())
}

fn accept(
    listener: &UnixListener,
    on_client: impl Fn(UnixStream),
) {
    for stream in listener.incoming().flatten() {
        on_client(stream);
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    #[ignore = "real-infra: binds a real unix socket in the temp dir"]
    fn listening_again_on_a_used_path_succeeds() {
        let dir = std::env::temp_dir().join(format!("crowbar-socket-{}", std::process::id()));
        std::fs::create_dir_all(&dir).unwrap();
        let path = dir.join("driver.sock");
        for attempt in 0..2 {
            listen(&path, drop).unwrap_or_else(|error| panic!("{attempt}: {error}"));
            assert!(UnixStream::connect(&path).is_ok(), "{attempt}");
        }
        std::fs::remove_dir_all(&dir).unwrap();
    }
}
