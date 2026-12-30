use std::sync::Arc;

use http::HeaderValue;
use protocol::HostId;

use crate::error::Error;
use crate::host::hosts::HostRegistry;
use crate::transport::remote::dial::Host;
use crate::transport::remote::secrets::TokenStore;
use crate::transport::remote::secrets::credential_io::load;

#[derive(Debug)]
pub(crate) struct PairedHost {
    pub(crate) hosts: Vec<Host>,
    pub(crate) authorization: HeaderValue,
}

impl PairedHost {
    pub(crate) async fn load(
        registry: &HostRegistry,
        tokens: &Arc<dyn TokenStore>,
        host_id: &HostId,
    ) -> Result<Self, Error> {
        let known = registry
            .known(host_id)
            .ok_or_else(|| Error::UnknownHost(host_id.clone()))?;
        let credential = load(tokens, host_id).await?;
        Ok(Self {
            authorization: bearer(credential.token())?,
            hosts: known
                .addresses()
                .into_iter()
                .map(|endpoint| Host::paired(endpoint, &credential))
                .collect(),
        })
    }
}

pub(crate) fn bearer(token: &str) -> Result<HeaderValue, Error> {
    let mut value = HeaderValue::from_str(&format!("Bearer {token}")).map_err(Error::BadToken)?;
    value.set_sensitive(true);
    Ok(value)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::transport::remote::secrets::MemoryTokenStore;

    #[test]
    fn a_bearer_header_is_sensitive_and_refuses_newlines() {
        assert!(bearer("abc").unwrap().is_sensitive());
        assert!(matches!(bearer("a\nb"), Err(Error::BadToken(_))));
    }

    #[tokio::test]
    async fn a_host_with_no_registration_or_credential_is_never_dialled() {
        let registry = HostRegistry::in_memory();
        let tokens: Arc<dyn TokenStore> = Arc::new(MemoryTokenStore::default());
        let id = HostId::new("host-1").unwrap();
        assert!(matches!(
            PairedHost::load(&registry, &tokens, &id).await,
            Err(Error::UnknownHost(_))
        ));
        registry
            .insert_blocking(
                id.clone(),
                crate::host::hosts::Endpoint::parse("10.0.0.2:7000").unwrap(),
            )
            .unwrap();
        assert!(matches!(
            PairedHost::load(&registry, &tokens, &id).await,
            Err(Error::NoCredential)
        ));
    }
}
