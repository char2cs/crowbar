mod document;
mod ide_owner;
mod lsp;
mod query;
mod space;

use std::fmt;

use crate::request::route::query::encode;

pub use ide_owner::IdeOwner;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Route {
    path: String,
}

impl Route {
    fn at(path: String) -> Self {
        Self { path }
    }

    pub fn file_tree(
        owner: &str,
        directory: &str,
    ) -> Self {
        let base = IdeOwner::parse(owner).base();
        let directory = encode(directory);
        Self::at(format!("{base}/files/tree?path={directory}"))
    }

    pub fn document_content(
        owner: &str,
        path: &str,
    ) -> Self {
        Self::at(document::content(&IdeOwner::parse(owner), path))
    }

    pub fn host_document_content(path: &str) -> Self {
        Self::at(document::host_content(path))
    }

    pub fn operation_cancel(operation: &str) -> Self {
        Self::at(format!("/v1/operations/{operation}/cancel"))
    }

    pub fn browse(path: &str) -> Self {
        Self::at(format!("/v1/system/browse?path={}", encode(path)))
    }
}

impl fmt::Display for Route {
    fn fmt(
        &self,
        formatter: &mut fmt::Formatter<'_>,
    ) -> fmt::Result {
        formatter.write_str(&self.path)
    }
}

impl From<Route> for String {
    fn from(route: Route) -> Self {
        route.path
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_row_s_tree_and_documents_are_asked_for_under_the_row() {
        let cases = [
            (
                Route::file_tree("row:p1:f2", "src"),
                "/v1/spaces/p1/folders/f2/files/tree?path=src",
            ),
            (
                Route::file_tree("t1", "."),
                "/v1/threads/t1/files/tree?path=.",
            ),
            (
                Route::document_content("row:p1:f2", "a b.rs"),
                "/v1/documents/content?folder=f2&path=a%20b.rs",
            ),
            (
                Route::document_content("t1", "a.rs"),
                "/v1/documents/content?workspace=t1&path=a.rs",
            ),
        ];
        for (route, path) in cases {
            assert_eq!(String::from(route), path);
        }
    }

    #[test]
    fn the_browse_route_encodes_its_path() {
        assert_eq!(
            String::from(Route::browse("/my docs")),
            "/v1/system/browse?path=/my%20docs"
        );
    }

    #[test]
    fn an_operation_is_cancelled_under_its_own_id() {
        let route = String::from(Route::operation_cancel("o1"));
        assert_eq!(route, "/v1/operations/o1/cancel");
    }
}
