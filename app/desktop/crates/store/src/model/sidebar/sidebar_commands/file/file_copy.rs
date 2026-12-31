use std::path::{Path, PathBuf};
use std::sync::Arc;

use base64::Engine as _;
use base64::engine::general_purpose::STANDARD;
use sidebar::Error;

use crate::model::live::DocumentBody;
use crate::model::live::Files;
use crate::model::sidebar::sidebar_commands::SidebarCommands;
use crate::model::sidebar::sidebar_commands::file::fetching::Fetching;
use crate::model::sidebar::sidebar_commands::file::file_session::{BASE64, FileSession};
use crate::model::sidebar::sidebar_commands::file_done::FileDone;
use crate::model::sidebar::sidebar_commands::file_error::FileError;

fn bytes_of(body: DocumentBody) -> Result<Vec<u8>, FileError> {
    if body.encoding != BASE64 {
        return Ok(body.content.into_bytes());
    }
    Ok(STANDARD.decode(&body.content)?)
}

async fn fetch(
    session: &FileSession,
    path: &str,
) -> Result<Vec<u8>, FileError> {
    bytes_of(session.read(path).await?)
}

fn write_alone(
    files: &dyn Files,
    copy: &Path,
    bytes: &[u8],
) -> std::io::Result<()> {
    if let Some(folder) = copy.parent() {
        files.clear(folder)?;
    }
    files.write(copy, bytes)
}

async fn keep(
    files: Arc<dyn Files>,
    copy: PathBuf,
    bytes: Vec<u8>,
) -> Result<PathBuf, FileError> {
    let path = copy.clone();
    let write = move || write_alone(files.as_ref(), &path, &bytes);
    match tokio::task::spawn_blocking(write).await? {
        Ok(()) => Ok(copy),
        Err(source) => Err(FileError::Local { path: copy, source }),
    }
}

impl SidebarCommands {
    pub fn read_file(
        &self,
        path: &str,
        done: FileDone<Vec<u8>>,
    ) -> Result<Fetching, Error> {
        let session = FileSession::of(&self.hub, self.follower).map_err(Error::from)?;
        let path = path.to_owned();
        let task = self
            .handle
            .spawn(async move { done(fetch(&session, &path).await) });
        Ok(Fetching::stopped_by(move || task.abort()))
    }

    pub fn keep_alone(
        &self,
        copy: PathBuf,
        bytes: Vec<u8>,
        done: FileDone<PathBuf>,
    ) {
        let files = Arc::clone(&self.files);
        self.handle
            .spawn(async move { done(keep(files, copy, bytes).await) });
    }
}

#[cfg(test)]
mod tests {
    use tokio::sync::oneshot;

    use super::*;
    use crate::test_support::{FakeDaemon, FakeFiles, followed_commands};

    const ROUTE: &str = "/v1/documents/content?workspace=hc&path=a.bin";

    fn commands() -> (SidebarCommands, Arc<FakeDaemon>, Arc<FakeFiles>) {
        let files = Arc::new(FakeFiles::default());
        let (commands, daemon) = followed_commands(Arc::new(|_| {}), &files);
        (commands, daemon, files)
    }

    async fn read(commands: &SidebarCommands) -> Result<Vec<u8>, FileError> {
        let (told, heard) = oneshot::channel();
        let done = Box::new(|read| drop(told.send(read)));
        let fetching = commands.read_file("a.bin", done).unwrap();
        let read = heard.await.unwrap();
        drop(fetching);
        read
    }

    #[tokio::test]
    async fn a_fetch_that_is_let_go_brings_nothing() {
        let (commands, daemon, _) = commands();
        daemon.ok("GET", ROUTE, r#"{"content":"AP8K","encoding":"base64"}"#);
        let (told, heard) = oneshot::channel();
        let done = Box::new(|read| drop(told.send(read)));
        drop(commands.read_file("a.bin", done).unwrap());
        assert!(heard.await.is_err());
    }

    async fn kept(
        commands: &SidebarCommands,
        copy: &str,
    ) -> Result<PathBuf, FileError> {
        let (told, heard) = oneshot::channel();
        let done = Box::new(|kept| drop(told.send(kept)));
        commands.keep_alone(copy.into(), b"x".to_vec(), done);
        heard.await.unwrap()
    }

    const CASES: [(&str, &str, &str); 3] = [
        ("é", "utf-8", "Some([195, 169])"),
        ("AP8K", BASE64, "Some([0, 255, 10])"),
        ("%%", BASE64, "None"),
    ];

    fn body(
        content: &str,
        encoding: &str,
    ) -> DocumentBody {
        DocumentBody {
            content: content.into(),
            encoding: encoding.into(),
            version: None,
        }
    }

    #[test]
    fn a_file_arrives_byte_for_byte_whatever_it_holds() {
        for (content, encoding, expected) in CASES {
            let bytes = bytes_of(body(content, encoding)).ok();
            assert_eq!(format!("{bytes:?}"), expected, "{content}");
        }
    }

    #[tokio::test]
    async fn a_file_is_read_from_its_computer() {
        let (commands, daemon, _) = commands();
        daemon.ok("GET", ROUTE, r#"{"content":"AP8K","encoding":"base64"}"#);
        assert_eq!(read(&commands).await.unwrap(), [0, 255, 10]);
    }

    #[tokio::test]
    async fn a_file_that_is_too_large_is_refused_in_the_computers_words() {
        let (commands, daemon, _) = commands();
        let refusal = r#"{"success":false,"error":"file too large"}"#;
        daemon.answer(("GET", ROUTE), 413, refusal);
        let refused = read(&commands).await.unwrap_err();
        assert_eq!(refused.to_string(), "file too large");
    }

    #[tokio::test]
    async fn a_copy_takes_the_place_of_the_one_before_it() {
        let (commands, _, files) = commands();
        files.put("/tmp/other", b"y");
        kept(&commands, "/tmp/shared/a.txt").await.unwrap();
        kept(&commands, "/tmp/shared/b.txt").await.unwrap();
        assert_eq!(files.text(Path::new("/tmp/shared/a.txt")), None);
        assert_eq!(files.text(Path::new("/tmp/shared/b.txt")), Some("x".into()));
        assert_eq!(files.text(Path::new("/tmp/other")), Some("y".into()));
        files.refuse_writes();
        assert!(kept(&commands, "/tmp/shared/c.txt").await.is_err());
    }
}
