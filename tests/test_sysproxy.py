from darvazeh import sysproxy


def test_firefox_block_is_replaced_not_duplicated():
    old = ('user_pref("a", 1);\n'
           "// >>> IranConnect (remove this block to undo)\n"
           'user_pref("network.proxy.type", 2);\n'
           "// <<< IranConnect\n")
    stripped = sysproxy._ff_strip(old)
    assert "IranConnect" not in stripped
    assert 'user_pref("a", 1);' in stripped


def test_pac_url():
    assert sysproxy.pac_url(8899) == "http://127.0.0.1:8899/proxy.pac"
