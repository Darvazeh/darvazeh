"""Run every test with a throwaway HOME so nothing touches the real user settings."""
import os
import tempfile

os.environ["HOME"] = tempfile.mkdtemp(prefix="darvazeh-test-home-")
