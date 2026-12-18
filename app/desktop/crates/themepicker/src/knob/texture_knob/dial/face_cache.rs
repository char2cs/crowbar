use std::sync::Arc;

use gpui::RenderImage;
use gradient::{TextureKind, Tile};

type Key = (TextureKind, u32);
type Face = (Key, Option<Arc<RenderImage>>);

#[derive(Debug, Default)]
pub(in super::super) struct FaceCache {
    faces: Vec<Face>,
}

impl FaceCache {
    pub(in super::super) fn face(
        &mut self,
        kind: TextureKind,
        scale: f32,
    ) -> Option<Arc<RenderImage>> {
        let key = (kind, scale.to_bits());
        if let Some((_, face)) = self.faces.iter().find(|(kept, _)| *kept == key) {
            return face.clone();
        }
        let face = decode(kind, scale);
        self.faces.push((key, face.clone()));
        face
    }

    pub(in super::super) fn drawn(&self) -> impl Iterator<Item = Arc<RenderImage>> {
        let faces = self.faces.iter().filter_map(|(_, face)| face.clone());
        faces.collect::<Vec<_>>().into_iter()
    }
}

fn decode(
    kind: TextureKind,
    scale: f32,
) -> Option<Arc<RenderImage>> {
    match kind.tile(scale) {
        Ok(tile) => tile.as_ref().and_then(image_of),
        Err(error) => {
            tracing::warn!(%error, "a texture tile could not be decoded");
            None
        },
    }
}

fn image_of(tile: &Tile) -> Option<Arc<RenderImage>> {
    let bgra = tile.bgra().to_vec();
    let pixels = image::RgbaImage::from_raw(tile.width(), tile.height(), bgra)?;
    Some(Arc::new(RenderImage::new([image::Frame::new(pixels)])))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_tile_is_decoded_once_per_kind_and_scale() {
        let mut cache = FaceCache::default();
        let first = cache.face(TextureKind::Sand, 2.0).expect("sand");
        assert_eq!(cache.face(TextureKind::Sand, 2.0), Some(Arc::clone(&first)));
        let other = cache.face(TextureKind::Sand, 1.0).expect("sand");
        assert_ne!(first.size(0), other.size(0), "per scale");
        assert_eq!(cache.face(TextureKind::None, 2.0), None, "no tile");
        assert_eq!(cache.drawn().count(), 2, "kept");
    }
}
