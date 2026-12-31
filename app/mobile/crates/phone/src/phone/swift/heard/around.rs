use protocol::{DeviceTrait, SafeArea, Surroundings};
use sheet::Answer;

#[must_use]
pub fn around(told: &Answer) -> Option<Surroundings> {
    let Answer::Surroundings {
        safe_area, traits, ..
    } = told
    else {
        return None;
    };
    let safe_area = SafeArea {
        top: 0.0,
        left: safe_area.left,
        bottom: safe_area.bottom,
        right: safe_area.right,
    };
    let traits = traits.iter().copied().map(as_a_page_knows_it).collect();
    Some(Surroundings { safe_area, traits })
}

fn as_a_page_knows_it(told: sheet::DeviceTrait) -> DeviceTrait {
    match told {
        sheet::DeviceTrait::IncreasedContrast => DeviceTrait::IncreasedContrast,
        sheet::DeviceTrait::BoldText => DeviceTrait::BoldText,
        sheet::DeviceTrait::ReducedMotion => DeviceTrait::ReducedMotion,
        sheet::DeviceTrait::HardwareKeyboard => DeviceTrait::HardwareKeyboard,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_page_stands_below_our_header_and_above_the_edge() {
        let told = r#"{"kind":"surroundings","safeArea":{"top":59,"left":1,"bottom":34,"right":2},"dark":false,"textScale":1,"traits":["reducedMotion","hardwareKeyboard"]}"#;
        let told = around(&Answer::from_json(told).unwrap());
        let safe_area = SafeArea {
            top: 0.0,
            left: 1.0,
            bottom: 34.0,
            right: 2.0,
        };
        let traits = vec![DeviceTrait::ReducedMotion, DeviceTrait::HardwareKeyboard];
        assert_eq!(told, Some(Surroundings { safe_area, traits }));
        assert_eq!(around(&Answer::NewThread), None);
    }
}
