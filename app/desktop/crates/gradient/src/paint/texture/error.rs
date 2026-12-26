use crate::paint::texture::TextureKind;

#[derive(Debug, thiserror::Error)]
pub enum Error {
    #[error("the {texture:?} texture is not a readable PNG")]
    Decode {
        texture: TextureKind,
        #[source]
        source: image::ImageError,
    },
}
