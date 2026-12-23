use std::fmt::Debug;
use std::io;
use std::path::Path;

pub(crate) trait ByteSource: Debug + Send + Sync {
    fn read_bytes(
        &self,
        path: &Path,
    ) -> io::Result<Vec<u8>>;

    fn is_folder(
        &self,
        path: &Path,
    ) -> bool;

    fn remove_file(
        &self,
        path: &Path,
    ) -> io::Result<()>;
}
