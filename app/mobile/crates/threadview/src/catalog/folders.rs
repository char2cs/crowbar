use sidebar::HostId;
use store::FolderListing;

pub trait Folders {
    fn listing(
        &self,
        host: &HostId,
        path: &str,
    ) -> Option<FolderListing>;

    fn ask(
        &self,
        host: &HostId,
        path: &str,
    );
}
