use protocol::Params;

use crate::error::Result;

const SURFACE: &str = "surface";

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum ComposerSurface {
    Modal,
    Welcome,
}

impl ComposerSurface {
    pub(crate) fn of(params: &Params) -> Option<Self> {
        let read = params.get(SURFACE)?;
        [Self::Modal, Self::Welcome]
            .into_iter()
            .find(|surface| surface.name() == read)
    }

    pub(crate) fn tagged(
        self,
        params: Params,
    ) -> Result<Params> {
        Ok(params.with(SURFACE, self.name())?)
    }

    fn name(self) -> &'static str {
        match self {
            Self::Modal => "modal",
            Self::Welcome => "welcome",
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_surface_reads_back_from_the_params_it_tagged_and_untagged_params_have_none() {
        assert_eq!(ComposerSurface::of(&Params::default()), None);
        let cases = [
            (ComposerSurface::Modal, "modal"),
            (ComposerSurface::Welcome, "welcome"),
        ];
        for (surface, name) in cases {
            let params = surface.tagged(Params::default()).unwrap();
            assert_eq!(params.get(SURFACE), Some(name));
            assert_eq!(ComposerSurface::of(&params), Some(surface), "{name}");
        }
    }
}
