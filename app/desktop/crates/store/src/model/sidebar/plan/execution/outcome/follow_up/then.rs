use serde::Deserialize;

use super::param::Param;

#[derive(Deserialize)]
#[serde(tag = "kind", rename_all = "kebab-case")]
pub(super) enum Then {
    OpenIdeTab {
        tab: String,
        #[serde(default)]
        params: Vec<Param>,
    },
    OpenThread {
        thread: String,
    },
    EnterFolder {
        folder: String,
    },
    RevealFolder {
        folder: String,
    },
    ShowPanel {
        panel: String,
    },
    OpenNewThread {
        parent: String,
        mode: String,
    },
    Attach {
        #[serde(rename = "attachmentType")]
        type_id: String,
        #[serde(rename = "blob")]
        blob_key: String,
    },
    #[serde(other)]
    Ignored,
}
