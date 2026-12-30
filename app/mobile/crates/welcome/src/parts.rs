pub(crate) mod space;
pub(crate) mod spaces;
pub(crate) mod start;
pub(crate) mod threads;

use std::rc::Rc;
use std::sync::Arc;

use tokio::runtime::Handle;
use transport::Transport;

use crate::parts::spaces::Spaces;
use crate::parts::start::Start;

pub struct Parts {
    pub transport: Arc<Transport>,
    pub runtime: Handle,
    pub spaces: Rc<dyn Spaces>,
    pub device: String,
    pub start: Start,
}

impl std::fmt::Debug for Parts {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("Parts")
            .field("device", &self.device)
            .field("start", &self.start)
            .finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use transport::{HostRegistry, MemoryTokenStore};

    use super::*;
    use crate::view::test_support::shelf::Shelf;

    #[test]
    fn it_tells_who_asks_and_how_it_started() {
        let runtime = tokio::runtime::Builder::new_current_thread()
            .build()
            .unwrap();
        let registry = Arc::new(HostRegistry::in_memory());
        let tokens = Arc::new(MemoryTokenStore::default());
        let parts = Parts {
            transport: Arc::new(Transport::remote_only(registry, tokens)),
            runtime: runtime.handle().clone(),
            spaces: Rc::new(Shelf::default()),
            device: "phone".to_owned(),
            start: Start::First,
        };
        let told = format!("{parts:?}");
        assert_eq!(told, "Parts { device: \"phone\", start: First, .. }");
    }
}
