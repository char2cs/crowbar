mod document;
mod lsp;
mod query;

use std::fmt;

use crate::route::query::encode;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Route {
    path: String,
}

impl Route {
    fn at(path: String) -> Self {
        Self { path }
    }

    pub fn spaces() -> Self {
        Self::at("/v1/spaces".to_owned())
    }

    pub fn space(space: &str) -> Self {
        Self::at(format!("{}/{space}", Self::spaces()))
    }

    pub fn threads(space: &str) -> Self {
        Self::at(format!("{}/threads", Self::space(space)))
    }

    pub fn thread(
        space: &str,
        thread: &str,
    ) -> Self {
        Self::at(format!("{}/{thread}", Self::threads(space)))
    }

    pub fn folders(space: &str) -> Self {
        Self::at(format!("{}/folders", Self::space(space)))
    }

    pub fn folder(
        space: &str,
        folder: &str,
    ) -> Self {
        Self::at(format!("{}/{folder}", Self::folders(space)))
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
    fn space_routes_nest_threads_and_folders_under_their_space() {
        let cases = [
            (Route::spaces(), "/v1/spaces"),
            (Route::space("p"), "/v1/spaces/p"),
            (Route::threads("p"), "/v1/spaces/p/threads"),
            (Route::thread("p", "t"), "/v1/spaces/p/threads/t"),
            (Route::folders("p"), "/v1/spaces/p/folders"),
            (Route::folder("p", "f"), "/v1/spaces/p/folders/f"),
            (
                Route::browse("/my docs"),
                "/v1/system/browse?path=/my%20docs",
            ),
        ];
        for (route, path) in cases {
            assert_eq!(String::from(route), path);
        }
    }
}
