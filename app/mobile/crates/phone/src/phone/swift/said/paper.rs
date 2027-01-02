use std::io::Cursor;

use base64::Engine as _;
use base64::engine::general_purpose::STANDARD;
use gradient::{Conditions, Fill, Raster, SpaceTheme};
use image::{ImageFormat, RgbaImage};
use sheet::{Color, Grain, Ground, GroundFill, GroundLayer};

const BYTE: f64 = 255.0;
const PIXEL: usize = 4;

#[derive(Debug, PartialEq)]
pub(crate) struct Paper {
    pub(crate) size: [f64; 2],
    pub(crate) scale: f32,
    pub(crate) conditions: Conditions,
    pub(crate) below: SpaceTheme,
    pub(crate) above: Option<SpaceTheme>,
}

impl Paper {
    pub(crate) fn ground(&self) -> Ground {
        Ground {
            below: self.layer(&self.below),
            above: self.above.as_ref().map(|theme| self.layer(theme)),
        }
    }

    fn layer(
        &self,
        theme: &SpaceTheme,
    ) -> GroundLayer {
        GroundLayer {
            fill: self.fill(theme),
            grain: self.grain(theme),
        }
    }

    fn fill(
        &self,
        theme: &SpaceTheme,
    ) -> GroundFill {
        let fill = gradient::fill(theme, self.conditions);
        if let Fill::Solid(drawn) = fill {
            let color = color(drawn);
            return GroundFill::Solid { color };
        }
        let raster = Raster::of(&fill, self.size);
        let sides = (raster.width(), raster.height());
        GroundFill::Wash {
            png: png(sides, raster.into_bgra()),
        }
    }

    fn grain(
        &self,
        theme: &SpaceTheme,
    ) -> Option<Grain> {
        let texture = theme.texture();
        if texture.step() == 0 {
            return None;
        }
        let read = texture.kind().tile(self.scale);
        let tile = read
            .inspect_err(|error| tracing::warn!(%error, "a texture could not be decoded"))
            .ok()??;
        Some(Grain {
            tile: png((tile.width(), tile.height()), tile.bgra().to_vec()),
            scale: self.scale,
            opacity: ui::single_precision(texture.opacity()),
        })
    }
}

fn color(drawn: gradient::Rgba) -> Color {
    let [red, green, blue] = drawn
        .channels()
        .map(|channel| ui::single_precision(channel / BYTE));
    Color {
        red,
        green,
        blue,
        alpha: ui::single_precision(drawn.alpha()),
    }
}

fn png(
    (width, height): (u32, u32),
    mut pixels: Vec<u8>,
) -> String {
    let (texels, _) = pixels.as_chunks_mut::<PIXEL>();
    for texel in texels {
        texel.swap(0, 2);
    }
    let picture = RgbaImage::from_raw(width, height, pixels);
    STANDARD.encode(picture.map_or_else(Vec::new, |picture| written(&picture)))
}

fn written(picture: &RgbaImage) -> Vec<u8> {
    let mut bytes = Cursor::new(Vec::new());
    if let Err(error) = picture.write_to(&mut bytes, ImageFormat::Png) {
        tracing::warn!(%error, "the ground could not be drawn for the card");
    }
    bytes.into_inner()
}

#[cfg(test)]
mod tests {
    use gradient::{Backing, Scheme};

    use super::*;

    fn paper() -> Paper {
        Paper {
            size: [402.0, 874.0],
            scale: 3.0,
            conditions: Conditions::new(Scheme::Light, Backing::Opaque),
            below: SpaceTheme::default(),
            above: None,
        }
    }

    fn two_colored() -> SpaceTheme {
        let mut theme = SpaceTheme::default();
        let preset = gradient::pages()
            .iter()
            .flatten()
            .find(|preset| preset.swatch().len() > 1);
        theme.field_mut().apply(preset.expect("a preset of colors"));
        theme
    }

    fn decoded(png: &str) -> RgbaImage {
        let bytes = STANDARD.decode(png).expect("base64");
        image::load_from_memory(&bytes)
            .expect("a picture")
            .into_rgba8()
    }

    #[test]
    fn a_gradient_is_the_raster_the_page_is_painted_with() {
        let theme = two_colored();
        let layer = paper().layer(&theme);
        let GroundFill::Wash { png } = layer.fill else {
            panic!("a wash: {layer:?}");
        };
        let picture = decoded(&png);
        let fill = gradient::fill(&theme, paper().conditions);
        let raster = Raster::of(&fill, paper().size);
        assert_eq!(picture.dimensions(), (raster.width(), raster.height()));
        let [blue, green, red, alpha] = raster.into_bgra().first_chunk().copied().expect("a texel");
        assert_eq!(picture.get_pixel(0, 0).0, [red, green, blue, alpha]);
        assert_eq!(alpha, 255, "one copy of it is the whole ground");
        assert_eq!(layer.grain, None);
    }

    #[test]
    fn a_plain_space_is_one_color_and_a_texture_comes_as_its_tile() {
        let mut theme = SpaceTheme::default();
        theme.texture_mut().turn_to(1.0, 0.0);
        let layer = paper().layer(&theme);
        assert!(matches!(layer.fill, GroundFill::Solid { .. }), "{layer:?}");
        let grain = layer.grain.expect("a texture");
        let tile = theme
            .texture()
            .kind()
            .tile(3.0)
            .expect("read")
            .expect("a tile");
        assert_eq!(
            decoded(&grain.tile).dimensions(),
            (tile.width(), tile.height())
        );
        assert!(grain.opacity > 0.0);
        assert_eq!(grain.scale, 3.0);
    }
}
