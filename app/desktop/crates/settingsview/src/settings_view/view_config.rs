use std::rc::Rc;

use settings::{PageId, RecordBackend, Schema};

use crate::settings_view::webview_host::WebviewHost;

pub struct ViewConfig {
    pub(crate) schema: Schema,
    pub(crate) settings: Rc<dyn settings::Backend>,
    pub(crate) records: Rc<dyn RecordBackend>,
    pub(crate) page: Option<PageId>,
    pub(crate) webviews: Option<Rc<dyn WebviewHost>>,
    pub(crate) schemas: Option<SchemaSource>,
}

pub(crate) type SchemaSource = Rc<dyn Fn() -> Option<Schema>>;

impl ViewConfig {
    pub fn new(
        schema: Schema,
        settings: Rc<dyn settings::Backend>,
        records: Rc<dyn RecordBackend>,
    ) -> Self {
        Self {
            schema,
            settings,
            records,
            page: None,
            webviews: None,
            schemas: None,
        }
    }

    #[must_use]
    pub fn page(
        mut self,
        page: PageId,
    ) -> Self {
        self.page = Some(page);
        self
    }

    #[must_use]
    pub fn schemas(
        mut self,
        source: SchemaSource,
    ) -> Self {
        self.schemas = Some(source);
        self
    }

    #[must_use]
    pub fn webviews(
        mut self,
        host: Rc<dyn WebviewHost>,
    ) -> Self {
        self.webviews = Some(host);
        self
    }
}

impl std::fmt::Debug for ViewConfig {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter.debug_struct("ViewConfig").finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use super::*;
    use settings::{FakeBackend, default_schema};

    fn config() -> ViewConfig {
        let backend = FakeBackend::default();
        ViewConfig::new(
            default_schema().unwrap(),
            Rc::new(backend.clone()),
            Rc::new(backend),
        )
    }

    #[test]
    fn starts_without_a_deep_link() {
        let config = config();
        assert!(config.page.is_none());
    }
}
