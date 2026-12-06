use std::io::{self, BufRead, BufReader, Write};
use std::os::unix::net::{UnixListener, UnixStream};
use std::path::Path;
use std::sync::mpsc;
use std::thread;

use crate::automation::frame::Frame;
use crate::automation::job::Job;
use crate::automation::outcome::Outcome;
use crate::automation::protocol;
use crate::automation::reply::Reply;

const CLOSED: &str = "the shell is closing";

pub(crate) fn listen(
    path: &Path,
    jobs: async_channel::Sender<Job>,
) -> io::Result<()> {
    match std::fs::remove_file(path) {
        Err(error) if error.kind() != io::ErrorKind::NotFound => return Err(error),
        _ => {},
    }
    let listener = UnixListener::bind(path)?;
    thread::Builder::new()
        .name("driver-accept".into())
        .spawn(move || accept(&listener, &jobs))?;
    Ok(())
}

fn accept(
    listener: &UnixListener,
    jobs: &async_channel::Sender<Job>,
) {
    for stream in listener.incoming().flatten() {
        start_client(stream, jobs.clone());
    }
}

fn start_client(
    stream: UnixStream,
    jobs: async_channel::Sender<Job>,
) {
    let started = thread::Builder::new()
        .name("driver-client".into())
        .spawn(move || serve_stream(&stream, &jobs));
    if let Err(error) = started {
        tracing::warn!(%error, "a driver client could not be served");
    }
}

fn serve_stream(
    stream: &UnixStream,
    jobs: &async_channel::Sender<Job>,
) {
    let Ok(writer) = stream.try_clone() else {
        return;
    };
    if let Err(error) = serve(BufReader::new(stream), writer, jobs) {
        tracing::debug!(%error, "a driver client left");
    }
}

pub(crate) fn serve(
    reader: impl BufRead,
    mut writer: impl Write,
    jobs: &async_channel::Sender<Job>,
) -> io::Result<()> {
    for line in reader.lines() {
        let reply = answer(&line?, jobs);
        let mut text = serde_json::to_string(&reply).map_err(io::Error::other)?;
        text.push('\n');
        writer.write_all(text.as_bytes())?;
        writer.flush()?;
    }
    Ok(())
}

fn answer(
    line: &str,
    jobs: &async_channel::Sender<Job>,
) -> Reply {
    match protocol::parse(line) {
        Ok(frame) => run(frame, jobs),
        Err(refused) => refused,
    }
}

fn run(
    Frame { id, request }: Frame,
    jobs: &async_channel::Sender<Job>,
) -> Reply {
    let (reply, outcome) = mpsc::channel();
    let outcome = jobs.send_blocking(Job { request, reply }).map_or_else(
        |_| Outcome::failed(CLOSED),
        |()| outcome.recv().unwrap_or_else(|_| Outcome::failed(CLOSED)),
    );
    Reply { id, outcome }
}

#[cfg(test)]
mod tests {
    use std::io::Cursor;

    use super::*;
    use crate::automation::request::Request;

    fn answer_jobs(
        jobs: &async_channel::Receiver<Job>,
        outcome: &Outcome,
    ) -> Vec<Request> {
        let mut seen = Vec::new();
        while let Ok(job) = jobs.recv_blocking() {
            seen.push(job.request);
            job.reply.send(outcome.clone()).unwrap();
        }
        seen
    }

    fn written(
        input: &str,
        jobs: &async_channel::Sender<Job>,
    ) -> String {
        let mut written = Vec::new();
        serve(Cursor::new(input.to_owned()), &mut written, jobs).unwrap();
        String::from_utf8(written).unwrap()
    }

    #[test]
    fn lines_are_answered_in_order_and_only_good_ones_reach_the_driver() {
        let cases = [
            (
                "{\"id\":1,\"op\":\"ready\"}\n{\"id\":2,\"op\":\"keys\",\"chord\":\"mod+n\"}\n",
                "{\"id\":1,\"status\":\"ok\"}\n{\"id\":2,\"status\":\"ok\"}\n",
                vec![
                    Request::Ready,
                    Request::Keys {
                        chord: "mod+n".into(),
                    },
                ],
            ),
            (
                "nonsense\n",
                "{\"id\":0,\"status\":\"error\",\"message\":\"expected ident at line 1 column 2\"}\n",
                vec![],
            ),
            ("", "", vec![]),
        ];
        for (input, expected, requests) in cases {
            let (sender, receiver) = async_channel::unbounded();
            let driver = thread::spawn(move || answer_jobs(&receiver, &Outcome::Done));
            assert_eq!(written(input, &sender), expected, "{input:?}");
            drop(sender);
            assert_eq!(driver.join().unwrap(), requests, "{input:?}");
        }
    }

    #[test]
    fn listening_again_on_a_used_path_succeeds() {
        let dir = std::env::temp_dir().join(format!("crowbar-socket-{}", std::process::id()));
        std::fs::create_dir_all(&dir).unwrap();
        let path = dir.join("driver.sock");
        let (sender, _receiver) = async_channel::unbounded();
        for attempt in 0..2 {
            listen(&path, sender.clone()).unwrap_or_else(|error| panic!("{attempt}: {error}"));
            assert!(UnixStream::connect(&path).is_ok(), "{attempt}");
        }
        std::fs::remove_dir_all(&dir).unwrap();
    }

    #[test]
    fn a_closed_driver_is_reported_as_an_error_reply() {
        let (sender, receiver) = async_channel::unbounded();
        drop(receiver);
        let text = written("{\"id\":3,\"op\":\"quit\"}\n", &sender);
        assert!(text.contains(CLOSED), "{text}");
    }
}
