const OF_APPLE: &str = "iP";

type Model = (&'static str, &'static [&'static str]);

const MODELS: [Model; 63] = [
    ("iPhone 11", &["iPhone12,1"]),
    ("iPhone 11 Pro", &["iPhone12,3"]),
    ("iPhone 11 Pro Max", &["iPhone12,5"]),
    ("iPhone SE (2nd generation)", &["iPhone12,8"]),
    ("iPhone 12 mini", &["iPhone13,1"]),
    ("iPhone 12", &["iPhone13,2"]),
    ("iPhone 12 Pro", &["iPhone13,3"]),
    ("iPhone 12 Pro Max", &["iPhone13,4"]),
    ("iPhone 13 Pro", &["iPhone14,2"]),
    ("iPhone 13 Pro Max", &["iPhone14,3"]),
    ("iPhone 13 mini", &["iPhone14,4"]),
    ("iPhone 13", &["iPhone14,5"]),
    ("iPhone SE (3rd generation)", &["iPhone14,6"]),
    ("iPhone 14", &["iPhone14,7"]),
    ("iPhone 14 Plus", &["iPhone14,8"]),
    ("iPhone 14 Pro", &["iPhone15,2"]),
    ("iPhone 14 Pro Max", &["iPhone15,3"]),
    ("iPhone 15", &["iPhone15,4"]),
    ("iPhone 15 Plus", &["iPhone15,5"]),
    ("iPhone 15 Pro", &["iPhone16,1"]),
    ("iPhone 15 Pro Max", &["iPhone16,2"]),
    ("iPhone 16 Pro", &["iPhone17,1"]),
    ("iPhone 16 Pro Max", &["iPhone17,2"]),
    ("iPhone 16", &["iPhone17,3"]),
    ("iPhone 16 Plus", &["iPhone17,4"]),
    ("iPhone 16e", &["iPhone17,5"]),
    ("iPhone 17 Pro", &["iPhone18,1"]),
    ("iPhone 17 Pro Max", &["iPhone18,2"]),
    ("iPhone 17", &["iPhone18,3"]),
    ("iPhone Air", &["iPhone18,4"]),
    ("iPhone 17e", &["iPhone18,5"]),
    ("iPhone 18 Pro", &["iPhone19,2"]),
    ("iPhone 18 Pro Max", &["iPhone19,3", "iPhone19,7"]),
    ("iPhone Duo", &["iPhone19,4"]),
    (
        "iPad Pro 11-inch (1st generation)",
        &["iPad8,1", "iPad8,2", "iPad8,3", "iPad8,4"],
    ),
    (
        "iPad Pro 12.9-inch (3rd generation)",
        &["iPad8,5", "iPad8,6", "iPad8,7", "iPad8,8"],
    ),
    (
        "iPad Pro 11-inch (2nd generation)",
        &["iPad8,9", "iPad8,10"],
    ),
    (
        "iPad Pro 12.9-inch (4th generation)",
        &["iPad8,11", "iPad8,12"],
    ),
    ("iPad mini (5th generation)", &["iPad11,1", "iPad11,2"]),
    ("iPad Air (3rd generation)", &["iPad11,3", "iPad11,4"]),
    ("iPad (8th generation)", &["iPad11,6", "iPad11,7"]),
    ("iPad (9th generation)", &["iPad12,1", "iPad12,2"]),
    ("iPad Air (4th generation)", &["iPad13,1", "iPad13,2"]),
    (
        "iPad Pro 11-inch (3rd generation)",
        &["iPad13,4", "iPad13,5", "iPad13,6", "iPad13,7"],
    ),
    (
        "iPad Pro 12.9-inch (5th generation)",
        &["iPad13,8", "iPad13,9", "iPad13,10", "iPad13,11"],
    ),
    ("iPad Air (5th generation)", &["iPad13,16", "iPad13,17"]),
    ("iPad (10th generation)", &["iPad13,18", "iPad13,19"]),
    ("iPad mini (6th generation)", &["iPad14,1", "iPad14,2"]),
    (
        "iPad Pro 11-inch (4th generation)",
        &["iPad14,3", "iPad14,4"],
    ),
    (
        "iPad Pro 12.9-inch (6th generation)",
        &["iPad14,5", "iPad14,6"],
    ),
    ("iPad Air 11-inch (M2)", &["iPad14,8", "iPad14,9"]),
    ("iPad Air 13-inch (M2)", &["iPad14,10", "iPad14,11"]),
    ("iPad Air 11-inch (M3)", &["iPad15,3", "iPad15,4"]),
    ("iPad Air 13-inch (M3)", &["iPad15,5", "iPad15,6"]),
    ("iPad (A16)", &["iPad15,7", "iPad15,8"]),
    ("iPad mini (A17 Pro)", &["iPad16,1", "iPad16,2"]),
    ("iPad Pro 11-inch (M4)", &["iPad16,3", "iPad16,4"]),
    ("iPad Pro 13-inch (M4)", &["iPad16,5", "iPad16,6"]),
    ("iPad Air 11-inch (M4)", &["iPad16,8", "iPad16,9"]),
    ("iPad Air 13-inch (M4)", &["iPad16,10", "iPad16,11"]),
    ("iPad Pro 11-inch (M5)", &["iPad17,1", "iPad17,2"]),
    ("iPad Pro 13-inch (M5)", &["iPad17,3", "iPad17,4"]),
    ("iPad mini (A20 Pro)", &["iPad19,1", "iPad19,2"]),
];

#[must_use]
pub fn name_of(
    machine: &str,
    told: impl FnOnce() -> String,
) -> String {
    if !machine.starts_with(OF_APPLE) {
        return told();
    }
    let mut models = MODELS.iter();
    let model = models.find(|(_, machines)| machines.contains(&machine));
    model.map_or(machine, |(name, _)| name).to_owned()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn two_devices_are_told_apart_by_their_model() {
        const CASES: [(&str, &str); 6] = [
            ("iPhone18,3", "iPhone 17"),
            ("iPhone17,5", "iPhone 16e"),
            ("iPad17,3", "iPad Pro 13-inch (M5)"),
            ("iPad17,4", "iPad Pro 13-inch (M5)"),
            ("iPhone77,1", "iPhone77,1"),
            ("arm64", "Told by the system"),
        ];
        for (machine, wanted) in CASES {
            let name = name_of(machine, || "Told by the system".to_owned());
            assert_eq!(name, wanted, "{machine}");
        }
    }
}
