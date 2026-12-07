use crate::check::{Outcome, check};
use crate::crowbar::extension::fs::{self, Depth, Entry};

const OFFSET: u64 = 1 << 33;
const MODIFIED_MS: u64 = (1 << 41) | 5;

fn entries() -> Vec<Entry> {
    vec![
        Entry {
            name: "a".into(),
            dir: true,
            size: 0,
            modified_ms: MODIFIED_MS,
        },
        Entry {
            name: "b".into(),
            dir: false,
            size: u64::MAX,
            modified_ms: 0,
        },
    ]
}

pub fn run() -> Outcome {
    check("fs.read", fs::read("p", OFFSET, 64), Ok(vec![1, 2, 3]))?;
    check("fs.write", fs::write("p", &[4, 5]), Ok(()))?;
    check("fs.list", fs::list("d"), Ok(entries()))?;
    check("fs.stat", fs::stat("p"), Ok(entries().remove(1)))?;
    check("fs.remove-tree", fs::remove("p", Depth::Tree), Ok(()))?;
    check("fs.remove-single", fs::remove("p", Depth::Single), Ok(()))?;
    check("fs.rename", fs::rename("a", "b"), Ok(()))?;
    check("fs.mkdir", fs::mkdir("d"), Ok(()))
}
