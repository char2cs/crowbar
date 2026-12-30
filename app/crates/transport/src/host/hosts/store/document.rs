use std::collections::BTreeMap;
use std::path::Path;

use protocol::HostId;
use serde::{Deserialize, Serialize};
use serde_json::{Map, Value};

use crate::error::Error;
use crate::host::hosts::known_host::KnownHost;
use crate::host::hosts::store::entry::Entry;
use crate::host::hosts::store::roster::Roster;
use crate::host::hosts::store::storage::Storage;
use crate::host::hosts::target::check_registrable;

const FILE_VERSION: u32 = 1;

#[derive(Debug, Serialize, Deserialize)]
pub(crate) struct Document {
    version: u32,
    hosts: Vec<Entry>,
    #[serde(flatten)]
    unknown: Map<String, Value>,
}

fn unsupported_version(
    path: &Path,
    found: u32,
) -> Error {
    Error::HostsVersion {
        path: path.to_path_buf(),
        found,
        supported: FILE_VERSION,
    }
}

fn entries(hosts: &BTreeMap<HostId, KnownHost>) -> Vec<Entry> {
    let entry = |(id, host): (&HostId, &KnownHost)| Entry {
        id: id.clone(),
        host: host.clone(),
    };
    hosts.iter().map(entry).collect()
}

impl Document {
    pub(crate) fn parse(
        path: &Path,
        bytes: &[u8],
    ) -> Result<Roster, Error> {
        let corrupt = |source| Error::HostsCorrupt {
            path: path.to_path_buf(),
            source,
        };
        let doc: Self = serde_json::from_slice(bytes).map_err(corrupt)?;
        if doc.version != FILE_VERSION {
            return Err(unsupported_version(path, doc.version));
        }
        let hosts = doc
            .hosts
            .into_iter()
            .try_fold(BTreeMap::new(), |mut hosts, entry| {
                insert_registrable_host(path, &mut hosts, entry).map(|()| hosts)
            })?;
        Ok(Roster {
            hosts,
            unknown: doc.unknown,
        })
    }

    pub(crate) fn save(
        storage: &dyn Storage,
        roster: &Roster,
    ) -> Result<(), Error> {
        let io = |source| Error::HostsIo {
            path: storage.location().to_path_buf(),
            source,
        };
        let doc = Self {
            version: FILE_VERSION,
            hosts: entries(&roster.hosts),
            unknown: roster.unknown.clone(),
        };
        let bytes = serde_json::to_vec_pretty(&doc).map_err(|e| io(e.into()))?;
        storage.store(&bytes).map_err(io)
    }

    pub(crate) fn load(storage: &dyn Storage) -> Result<Roster, Error> {
        let stored = storage.load().map_err(|source| Error::HostsIo {
            path: storage.location().to_path_buf(),
            source,
        })?;
        match stored {
            Some(bytes) => Self::parse(storage.location(), &bytes),
            None => Ok(Roster::default()),
        }
    }
}

fn insert_registrable_host(
    path: &Path,
    hosts: &mut BTreeMap<HostId, KnownHost>,
    entry: Entry,
) -> Result<(), Error> {
    let invalid = |why: String| Error::HostsInvalid {
        path: path.to_path_buf(),
        why,
    };
    check_registrable(&entry.id).map_err(|e| invalid(format!("host {}: {e}", entry.id)))?;
    if hosts.insert(entry.id.clone(), entry.host).is_some() {
        return Err(invalid(format!("host {} is listed twice", entry.id)));
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use std::path::PathBuf;

    use super::*;
    use crate::host::hosts::address::Endpoint;
    use crate::host::hosts::test_support::MemoryStorage;

    fn one_host() -> Roster {
        let mut roster = Roster::default();
        roster.hosts.insert(
            HostId::new("host-1").unwrap(),
            KnownHost::at(Endpoint::parse("a.example:3737").unwrap()),
        );
        roster
    }

    #[test]
    fn a_saved_list_reads_back_and_nothing_stored_is_an_empty_list() {
        let storage = MemoryStorage::shared();
        assert!(Document::load(storage.as_ref()).unwrap().hosts.is_empty());
        Document::save(storage.as_ref(), &one_host()).unwrap();
        assert_eq!(Document::load(storage.as_ref()).unwrap(), one_host());
    }

    #[test]
    fn a_failed_save_names_the_storage_and_keeps_the_stored_list() {
        let storage = MemoryStorage::shared();
        Document::save(storage.as_ref(), &one_host()).unwrap();
        storage.fail_writes();
        let error = Document::save(storage.as_ref(), &Roster::default()).unwrap_err();
        assert!(matches!(error, Error::HostsIo { .. }), "{error}");
        assert_eq!(Document::load(storage.as_ref()).unwrap(), one_host());
    }

    const CASES: [(&str, &str); 6] = [
        ("{not json", "corrupt"),
        (r#"{"version":9,"hosts":[]}"#, "version 9"),
        (
            r#"{"version":1,"hosts":[{"id":"Bad Id","endpoint":"a:1"}]}"#,
            "corrupt",
        ),
        (
            r#"{"version":1,"hosts":[{"id":"ok","endpoint":"nope"}]}"#,
            "corrupt",
        ),
        (
            r#"{"version":1,"hosts":[{"id":"localhost","endpoint":"a:1"}]}"#,
            "host localhost",
        ),
        (
            r#"{"version":1,"hosts":[{"id":"a","endpoint":"a:1"},{"id":"a","endpoint":"b:2"}]}"#,
            "host a is listed twice",
        ),
    ];

    #[test]
    fn a_corrupt_newer_or_unregistrable_file_is_an_error() {
        let path = PathBuf::from("hosts.json");
        for (text, wanted) in CASES {
            let err = Document::parse(&path, text.as_bytes()).unwrap_err();
            assert!(err.to_string().contains(wanted), "{text}: {err}");
        }
    }

    const OLDER: &str = r#"{
  "version": 1,
  "hosts": [
    {
      "id": "host-1",
      "endpoint": "a.example:3737"
    }
  ]
}"#;

    const NEWER: &str = r#"{
  "version": 1,
  "hosts": [
    {
      "id": "host-1",
      "endpoint": "a.example:3737",
      "otherAddresses": [
        "[fd00::2]:3737"
      ],
      "name": "Studio Mac",
      "colour": "red"
    }
  ],
  "sorting": "by name"
}"#;

    #[test]
    fn a_file_is_written_back_with_everything_it_held() {
        for text in [OLDER, NEWER] {
            let storage = MemoryStorage::shared();
            storage.store(text.as_bytes()).unwrap();
            let roster = Document::load(storage.as_ref()).unwrap();
            Document::save(storage.as_ref(), &roster).unwrap();
            let written = storage.load().unwrap().unwrap();
            assert_eq!(String::from_utf8(written).unwrap(), text);
        }
    }
}
