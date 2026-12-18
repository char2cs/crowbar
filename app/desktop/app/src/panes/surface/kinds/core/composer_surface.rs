use protocol::Params;

use crate::error::Result;

const SURFACE: &str = "surface";

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum ComposerSurface {
    Modal,
}

impl ComposerSurface {
    pub(crate) fn tagged(
        self,
        params: Params,
    ) -> Result<Params> {
        Ok(params.with(SURFACE, self.name())?)
    }

    fn name(self) -> &'static str {
        match self {
            Self::Modal => "modal",
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_modal_surface_tags_the_params_it_is_given() {
        let params = ComposerSurface::Modal.tagged(Params::default()).unwrap();
        assert_eq!(params.get(SURFACE), Some("modal"));
    }
}
