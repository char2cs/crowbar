use layout::Layout;
use stage::Page;

use crate::test_support::folder::TestFolder;

pub(crate) struct Start {
    pub(crate) folder: TestFolder,
    pub(crate) saved: Layout,
    pub(crate) page: Page,
}
