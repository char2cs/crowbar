use crate::request::route::Route;
use crate::request::route::query::encode;

impl Route {
    pub fn lsp(
        thread: &str,
        verb: &str,
    ) -> Self {
        Self::at(format!("/v1/threads/{thread}/lsp/{verb}"))
    }

    pub fn lsp_status(
        thread: &str,
        path: &str,
    ) -> Self {
        Self::at(format!(
            "{}?path={}",
            Self::lsp(thread, "status"),
            encode(path)
        ))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_threads_lsp_verbs_nest_under_it_and_the_status_names_its_file() {
        let cases = [
            (Route::lsp("c", "hover"), "/v1/threads/c/lsp/hover"),
            (
                Route::lsp_status("c", "src/a b.ts"),
                "/v1/threads/c/lsp/status?path=src/a%20b.ts",
            ),
        ];
        for (route, path) in cases {
            assert_eq!(String::from(route), path);
        }
    }
}
