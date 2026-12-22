use std::collections::HashMap;
use std::io::{self, Cursor, ErrorKind};
use std::path::{Path, PathBuf};
use std::sync::atomic::{AtomicU64, Ordering};
use std::sync::{Mutex, MutexGuard, PoisonError};

use crate::scheme::dropped::disk::disk_entry::DiskEntry;
use crate::scheme::dropped::disk::drop_disk::{DropDisk, Opened};

#[derive(Debug, Clone)]
enum Node {
    File(Vec<u8>),
    Dir,
    Link(PathBuf),
}

type Nodes = HashMap<PathBuf, (u64, Node)>;

#[derive(Debug, Default)]
pub(crate) struct MemoryDisk {
    nodes: Mutex<Nodes>,
    made: AtomicU64,
}

impl MemoryDisk {
    pub(crate) fn file(
        &self,
        path: &str,
        bytes: &[u8],
    ) -> PathBuf {
        self.put(path, Node::File(bytes.to_vec()))
    }

    pub(crate) fn dir(
        &self,
        path: &str,
    ) -> PathBuf {
        self.put(path, Node::Dir)
    }

    pub(crate) fn link(
        &self,
        path: &str,
        target: &str,
    ) -> PathBuf {
        self.put(path, Node::Link(PathBuf::from(target)))
    }

    fn put(
        &self,
        path: &str,
        node: Node,
    ) -> PathBuf {
        let identity = self.made.fetch_add(1, Ordering::Relaxed);
        self.nodes().insert(PathBuf::from(path), (identity, node));
        PathBuf::from(path)
    }

    fn nodes(&self) -> MutexGuard<'_, Nodes> {
        self.nodes.lock().unwrap_or_else(PoisonError::into_inner)
    }

    fn node(
        &self,
        path: &Path,
    ) -> io::Result<(u64, Node)> {
        self.nodes()
            .get(path)
            .cloned()
            .ok_or_else(|| io::Error::from(ErrorKind::NotFound))
    }
}

fn entry(
    identity: u64,
    node: &Node,
) -> DiskEntry {
    let len = match node {
        Node::File(bytes) => u64::try_from(bytes.len()).unwrap_or(u64::MAX),
        Node::Dir | Node::Link(_) => 0,
    };
    DiskEntry {
        identity: (1, identity),
        link: matches!(node, Node::Link(_)),
        file: matches!(node, Node::File(_)),
        len,
    }
}

impl DropDisk for MemoryDisk {
    fn entry_at(
        &self,
        path: &Path,
    ) -> io::Result<DiskEntry> {
        self.node(path)
            .map(|(identity, node)| entry(identity, &node))
    }

    fn open(
        &self,
        path: &Path,
    ) -> io::Result<Opened> {
        let (identity, node) = match self.node(path)? {
            (_, Node::Link(target)) => self.node(&target)?,
            found => found,
        };
        let content = match &node {
            Node::File(bytes) => bytes.clone(),
            Node::Dir | Node::Link(_) => Vec::new(),
        };
        Ok((entry(identity, &node), Box::new(Cursor::new(content))))
    }
}
