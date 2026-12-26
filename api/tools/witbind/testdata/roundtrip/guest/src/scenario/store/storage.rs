use crate::check::{Outcome, check};
use crate::crowbar::extension::storage::{self, Entry, Op};

const REVISION: u64 = 1 << 40;

pub fn run() -> Outcome {
    let entry = Entry {
        value: vec![1, 2],
        revision: REVISION,
    };
    check("storage.get", storage::get("k"), Ok(Some(entry)))?;
    check("storage.get-absent", storage::get("none"), Ok(None))?;
    check("storage.set", storage::set("k", &[3], Some(5)), Ok(6))?;
    check("storage.delete", storage::delete("k", None), Ok(()))?;
    let ops = [
        Op::Set(("a".into(), vec![1], Some(2))),
        Op::Delete(("b".into(), None)),
    ];
    check("storage.batch", storage::batch(&ops), Ok(()))?;
    check(
        "storage.list",
        storage::list("p"),
        Ok(vec!["a".to_string(), "b".to_string()]),
    )?;
    check("storage.blob-put", storage::blob_put("b", &[9]), Ok(()))?;
    check(
        "storage.blob-get",
        storage::blob_get("b"),
        Ok(Some(vec![9])),
    )?;
    check(
        "storage.blob-get-absent",
        storage::blob_get("none"),
        Ok(None),
    )?;
    check("storage.blob-delete", storage::blob_delete("b"), Ok(()))?;
    check(
        "storage.blob-list",
        storage::blob_list("p"),
        Ok(vec!["x".to_string()]),
    )
}
