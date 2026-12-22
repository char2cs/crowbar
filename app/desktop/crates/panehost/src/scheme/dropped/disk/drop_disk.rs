use std::io::{self, Read};
use std::path::Path;

use crate::scheme::dropped::disk::disk_entry::DiskEntry;

pub(crate) type Opened = (DiskEntry, Box<dyn Read + Send>);

pub(crate) trait DropDisk: std::fmt::Debug + Send + Sync {
    fn entry_at(
        &self,
        path: &Path,
    ) -> io::Result<DiskEntry>;

    fn open(
        &self,
        path: &Path,
    ) -> io::Result<Opened>;
}
