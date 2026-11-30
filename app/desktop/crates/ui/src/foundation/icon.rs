mod adapters;
mod assets;
mod icon_name;
mod logo;
mod logo_file;
mod material_entry;
mod material_icon;
mod material_table;
mod provider_glyph;
mod raster_cache;
mod rasterize;
mod wordmark;

pub use assets::assets;
pub use icon_name::IconName;
pub use logo::Logo;
pub use material_icon::MaterialIcon;
pub use material_table::MaterialTable;
pub use provider_glyph::ProviderGlyph;
pub use wordmark::Wordmark;

use gpui::{
    App, Bounds, Hsla, IntoElement, Pixels, RenderOnce, Styled as _, TransformationMatrix, Window,
    canvas, px, radians,
};

const DEFAULT_SIZE: Pixels = px(16.0);

#[derive(Debug, Clone, IntoElement)]
pub struct Icon {
    name: IconName,
    size: Pixels,
    color: Option<Hsla>,
    rotation: f32,
}

impl Icon {
    pub fn new(name: IconName) -> Self {
        Self {
            name,
            size: DEFAULT_SIZE,
            color: None,
            rotation: 0.0,
        }
    }

    #[must_use]
    pub fn size(
        mut self,
        size: Pixels,
    ) -> Self {
        self.size = size;
        self
    }

    #[must_use]
    pub fn color(
        mut self,
        color: Hsla,
    ) -> Self {
        self.color = Some(color);
        self
    }

    #[must_use]
    pub fn rotate(
        mut self,
        radians: f32,
    ) -> Self {
        self.rotation = radians;
        self
    }
}

fn paint(
    icon: &Icon,
    bounds: Bounds<Pixels>,
    window: &mut Window,
    cx: &mut App,
) {
    let color = icon.color.unwrap_or_else(|| window.text_style().color);
    let center = bounds.center().scale(window.scale_factor());
    let turn = TransformationMatrix::unit()
        .translate(center)
        .rotate(radians(icon.rotation))
        .translate(-center);
    let path = icon.name.path();
    let painted = window.paint_svg(
        bounds,
        path.into(),
        Some(icon.name.bytes()),
        turn,
        color,
        cx,
    );
    if let Err(error) = painted {
        tracing::warn!(%error, path, "an icon could not be painted");
    }
}

impl RenderOnce for Icon {
    fn render(
        self,
        _window: &mut Window,
        _cx: &mut App,
    ) -> impl IntoElement {
        let size = self.size;
        canvas(
            |_, _, _| (),
            move |bounds, (), window, cx| paint(&self, bounds, window, cx),
        )
        .size(size)
        .flex_none()
    }
}

#[cfg(test)]
mod tests {
    use gpui::{ParentElement as _, TestAppContext, div, red};

    use super::*;
    use crate::test_support::probe::open;

    #[gpui::test]
    fn an_icon_without_a_colour_paints_in_the_text_colour_around_it(cx: &mut TestAppContext) {
        let cx = open(cx, |_, _| {
            div()
                .text_color(red())
                .child(Icon::new(IconName::FolderFill))
        });
        let colours: Vec<Hsla> = cx.update(|window, _| {
            let sprites = &window.rendered_scene().monochrome_sprites;
            sprites.iter().map(|sprite| sprite.color).collect()
        });
        assert_eq!(colours, [red()]);
    }
}
