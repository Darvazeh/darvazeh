import XCTest
@testable import Darvazeh

final class StatusTests: XCTestCase {
    /// The example from docs/api.md.
    func testDecodesConnectedStatus() throws {
        let json = """
        {"state":"connected","mode":"iran","auto_connect":false,"since":1765878000.0,
         "current":"socks5://1.2.3.4:1080",
         "exit":{"exit_ip":"1.2.3.4","city":"Tehran","isp":"TCI","latency":0.41},
         "bytes_up":10240,"bytes_down":524288,"connections":3,
         "progress":[12,40,"Testing servers"],"updating":false,"pool_age_hours":1.5,
         "servers":[{"url":"socks5://1.2.3.4:1080","city":"Tehran","isp":"TCI","latency":0.41}],
         "stale_browsers":["firefox"],"log_seq":57,"future_field":true}
        """
        let s = try JSONDecoder().decode(Status.self, from: Data(json.utf8))
        XCTAssertEqual(s.state, .connected)
        XCTAssertEqual(s.exit?.city, "Tehran")
        XCTAssertEqual(s.progress, Status.Progress(done: 12, total: 40, message: "Testing servers"))
        XCTAssertEqual(s.progress?.fraction ?? 0, 0.3, accuracy: 0.001)
        XCTAssertEqual(s.servers.first?.latency, 0.41)
        XCTAssertEqual(s.staleBrowsers, ["firefox"])
        XCTAssertEqual(s.logSeq, 57)
    }

    /// What the Go and Python services send while disconnected.
    func testDecodesDisconnectedStatus() throws {
        let json = """
        {"state":"disconnected","mode":"all","auto_connect":true,"since":0,"current":null,"exit":{},
         "bytes_up":0,"bytes_down":0,"connections":0,"progress":null,"updating":false,
         "pool_age_hours":1000000000,"servers":[],"stale_browsers":[],"log_seq":1}
        """
        let s = try JSONDecoder().decode(Status.self, from: Data(json.utf8))
        XCTAssertEqual(s.state, .disconnected)
        XCTAssertNil(s.current)
        XCTAssertNil(s.progress)
        XCTAssertNil(s.exit?.exitIP)
        XCTAssertTrue(s.autoConnect)
    }

    func testFormat() {
        XCTAssertEqual(Format.ltr("1.2.3.4"), "\u{2066}1.2.3.4\u{2069}")
        XCTAssertEqual(Format.latency(nil), "—")
        XCTAssertEqual(Format.progress("Tested 3/10 - working: 2"), "Tested 3 of 10 · working: 2")
        XCTAssertEqual(Format.progress("Downloading list 2/9: Proxifly IR"), "Downloading list 2 of 9…")
        XCTAssertEqual(Format.progress("something new"), "something new")
    }

    func testShellQuoting() {
        XCTAssertEqual(Service.shellQuote("/Users/a b/it's"), "'/Users/a b/it'\\''s'")
        XCTAssertEqual(Service.appleScriptString("say \"hi\" \\"), "\"say \\\"hi\\\" \\\\\"")
    }
}
