use crate::phone::route::Route;
use crate::phone::route::keeping::keeper::Keeper;
use crate::phone::route::keeping::kept::Kept;

impl Route {
    #[must_use]
    pub fn read(keeper: &dyn Keeper) -> Self {
        let text = match keeper.read(Kept::Place) {
            Ok(Some(text)) => text,
            Ok(None) => return Self::default(),
            Err(error) => {
                tracing::warn!(%error, "the last place could not be read");
                return Self::default();
            },
        };
        let route = serde_json::from_str(&text);
        route.unwrap_or_else(|error| {
            tracing::warn!(%error, "the last place is not one this app knows");
            Self::default()
        })
    }

    pub fn save(
        &self,
        keeper: &dyn Keeper,
    ) {
        let text = serde_json::to_string(self).map_err(Into::into);
        if let Err(error) = text.and_then(|text| keeper.write(Kept::Place, &text)) {
            tracing::warn!(%error, "the place could not be kept");
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::phone::shown::test_support::shelf::Shelf;

    #[test]
    fn a_saved_route_comes_back() {
        let mut route = Route::default();
        route.enter_host("studio");
        route.walk(("crowbar", vec!["mobile".into()]));
        route.open_thread(("crowbar", "t1"));
        route.call_the_thread((Some("Ship it".into()), Some("Crowbar".into())));
        route.enter_host("laptop");
        let shelf = Shelf::default();
        route.save(&shelf);
        assert_eq!(Route::read(&shelf), route);
    }

    #[test]
    fn what_cannot_be_read_is_the_beginning() {
        for kept in [
            None,
            Some("no json"),
            Some(r#"{"stop":{"place":"moon"}}"#),
            Some("{}"),
        ] {
            let read = Route::read(&Shelf::holding(Kept::Place, kept));
            assert_eq!(read, Route::default(), "{kept:?}");
        }
    }
}
