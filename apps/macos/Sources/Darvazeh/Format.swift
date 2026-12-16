import Foundation

enum Format {
    /// Left-to-right isolate, so IPs and URLs read correctly inside Persian text.
    static func ltr(_ s: String) -> String { "\u{2066}\(s)\u{2069}" }

    static var isPersian: Bool { Language.isPersian }

    private static let persianCities: [String: String] = [
        "Tehran": "تهران", "Mashhad": "مشهد", "Isfahan": "اصفهان", "Esfahan": "اصفهان", "Shiraz": "شیراز",
        "Tabriz": "تبریز", "Karaj": "کرج", "Qom": "قم", "Ahvaz": "اهواز", "Kerman": "کرمان", "Rasht": "رشت",
        "Yazd": "یزد", "Urmia": "ارومیه", "Zanjan": "زنجان", "Arak": "اراک", "Hamadan": "همدان",
        "Kermanshah": "کرمانشاه", "Sari": "ساری", "Gorgan": "گرگان", "Bandar Abbas": "بندرعباس",
        "Qazvin": "قزوین", "Semnan": "سمنان", "Ardabil": "اردبیل", "Bushehr": "بوشهر", "Zahedan": "زاهدان",
        "Khorramabad": "خرم‌آباد", "Sanandaj": "سنندج", "Kish": "کیش", "Babol": "بابل", "Amol": "آمل",
    ]

    /// City in the app's language; unknown cities stay as given.
    static func city(_ name: String?) -> String {
        guard let name, !name.isEmpty else { return L("Iran") }
        if isPersian, let fa = persianCities[name] { return fa }
        return name
    }

    static func latency(_ seconds: Double?) -> String {
        guard let s = seconds, s > 0, s < 90 else { return "—" }
        return String(format: L("%d ms"), Int((s * 1000).rounded()))
    }

    private static let byteFormatter: ByteCountFormatter = {
        let f = ByteCountFormatter()
        f.countStyle = .file
        return f
    }()

    static func bytes(_ n: Int64) -> String { byteFormatter.string(fromByteCount: n) }

    static func speed(_ bytesPerSecond: Double) -> String {
        bytes(Int64(bytesPerSecond)) + L("/s")
    }

    static func duration(since: Double, now: Date = Date()) -> String {
        let f = DateComponentsFormatter()
        f.allowedUnits = [.hour, .minute, .second]
        f.zeroFormattingBehavior = .pad
        f.unitsStyle = .positional
        return f.string(from: max(0, now.timeIntervalSince1970 - since)) ?? ""
    }

    static func listAge(hours: Double) -> String {
        if hours > 1e8 { return L("Not updated yet") }
        if hours < 0.02 { return L("Updated just now") }
        if hours < 1 { return String(format: L("Updated %d minutes ago"), Int((hours * 60).rounded())) }
        return String(format: L("Updated %.1f hours ago"), hours)
    }

    /// The service's English progress messages in the app's language.
    static func progress(_ msg: String) -> String {
        let n = msg.split(whereSeparator: { !$0.isNumber }).compactMap { Int($0) }
        func f(_ key: String, _ args: CVarArg...) -> String { String(format: L(key), arguments: args) }
        if msg.hasPrefix("Downloading list"), n.count >= 2 { return f("Downloading list %d of %d…", n[0], n[1]) }
        if msg.hasPrefix("Testing the best"), n.count >= 1 { return f("Testing the best %d servers…", n[0]) }
        if msg.hasPrefix("Testing"), n.count >= 1 { return f("Testing %d Iranian servers…", n[0]) }
        if msg.hasPrefix("Tested"), n.count >= 3 { return f("Tested %d of %d · working: %d", n[0], n[1], n[2]) }
        if msg.hasPrefix("Checking the connection") { return L("Checking the connection…") }
        return msg
    }
}
