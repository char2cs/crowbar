use backdrop::{conditions_of, ground_of};
use gpui::Rgba;
use gradient::{Conditions, SidebarSide, SpaceTheme};
use sidebar::DockSide;
use ui::Theme;

pub(crate) fn beside(
    theme: &Theme,
    sidebar: &sidebar::Preferences,
) -> Conditions {
    conditions_of(theme)
        .with_sidebar(side_of(sidebar.side))
        .with_sidebar_width(sidebar.width)
}

fn side_of(docked: DockSide) -> SidebarSide {
    match docked {
        DockSide::Left => SidebarSide::Left,
        DockSide::Right => SidebarSide::Right,
    }
}

pub(super) fn crossfaded_ground(
    theme: &SpaceTheme,
    other: Option<&(SpaceTheme, f32)>,
    conditions: Conditions,
) -> Rgba {
    let ground = ground_of(theme, conditions);
    let Some((other, come)) = other else {
        return ground;
    };
    mixed(ground_of(other, conditions), ground, *come)
}

fn mixed(
    from: Rgba,
    to: Rgba,
    share: f32,
) -> Rgba {
    let step = |from: f32, to: f32| (to - from).mul_add(share, from);
    Rgba {
        r: step(from.r, to.r),
        g: step(from.g, to.g),
        b: step(from.b, to.b),
        a: step(from.a, to.a),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_mix_starts_on_the_one_colour_and_lands_on_the_other() {
        let grey = |shade: f32| Rgba {
            r: shade,
            g: shade,
            b: shade,
            a: 1.0,
        };
        for (share, shade) in [(0.0, 0.0), (0.5, 0.25), (1.0, 0.5)] {
            assert_eq!(mixed(grey(0.0), grey(0.5), share), grey(shade), "{share}");
        }
    }
}
