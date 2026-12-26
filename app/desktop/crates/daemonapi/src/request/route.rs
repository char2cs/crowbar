mod document;
mod lsp;
mod query;
mod space;

use std::fmt;

use crate::request::route::query::encode;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Route {
    path: String,
}

impl Route {
    fn at(path: String) -> Self {
        Self { path }
    }

    pub fn file_tree(
        thread: &str,
        directory: &str,
    ) -> Self {
        let directory = encode(directory);
        Self::at(format!("/v1/threads/{thread}/files/tree?path={directory}"))
    }

    pub fn document_content(
        workspace: &str,
        path: &str,
    ) -> Self {
        Self::at(document::content(workspace, path))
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
