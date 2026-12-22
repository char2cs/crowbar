use crate::request::route::Route;

impl Route {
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

    pub fn thread_retry(
        space: &str,
        thread: &str,
    ) -> Self {
        Self::at(format!("{}/retry", Self::thread(space, thread)))
    }

    pub fn decorations(space: &str) -> Self {
        Self::at(format!("{}/decorations", Self::space(space)))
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

    pub fn folder_retry(
        space: &str,
        folder: &str,
    ) -> Self {
        Self::at(format!("{}/retry", Self::folder(space, folder)))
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
            (
                Route::thread_retry("p", "t"),
                "/v1/spaces/p/threads/t/retry",
            ),
            (Route::folders("p"), "/v1/spaces/p/folders"),
            (Route::decorations("p"), "/v1/spaces/p/decorations"),
            (Route::folder("p", "f"), "/v1/spaces/p/folders/f"),
            (
                Route::folder_retry("p", "f"),
                "/v1/spaces/p/folders/f/retry",
            ),
        ];
        for (route, path) in cases {
            assert_eq!(String::from(route), path);
        }
    }
}
