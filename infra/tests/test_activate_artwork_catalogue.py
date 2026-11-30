from pathlib import Path
import sys
import unittest

sys.path.insert(0,str(Path(__file__).parents[1]))
import activate_artwork_catalogue as adapter
from native_presentation_transaction import MigrationBlocked


class ArtworkDropinTests(unittest.TestCase):
    def setUp(self):
        self.old = Path("/srv/projects/Vivoapk/old/source")
        self.new = Path("/srv/projects/Vivoapk/new/source")
        self.python = Path("/srv/projects/Vivoapk/old-venv/bin/python")
        self.replacement = Path("/srv/projects/Vivoapk/new/backend-venv/bin/python")
        self.data = (f"[Service]\nWorkingDirectory={self.old}/backend\n"
                     f"Environment=PYTHONPATH={self.old}/backend\nExecStart=\n"
                     f"ExecStart={self.python} -m uvicorn app.main:app --uds /tmp/backend.sock\n"
                     f"ReadWritePaths={self.old}\n").encode()

    def rewrite(self,data):
        return adapter.rewrite_dropin(data,self.old,self.new,self.python,self.replacement)

    def test_exact_reversible_change(self):
        value=self.rewrite(self.data)
        self.assertEqual(value,self.data.replace(str(self.old).encode(),str(self.new).encode())
                         .replace(str(self.python).encode(),str(self.replacement).encode()))
        self.assertIn(b"--uds /tmp/backend.sock",value)

    def test_actual_direct_uvicorn_launcher_preserves_arguments_and_postflight(self):
        launcher=self.python.parent/"uvicorn"
        new_launcher=self.replacement.parent/"uvicorn"
        direct=self.data.replace((str(self.python)+" -m uvicorn").encode(),str(launcher).encode())
        self.assertEqual(self.rewrite(direct),direct.replace(str(self.old).encode(),str(self.new).encode())
                         .replace(str(launcher).encode(),str(new_launcher).encode()))
        with self.assertRaises((MigrationBlocked,RuntimeError)):
            self.rewrite(direct.replace(b" --uds ",b" --port "))

    def test_socket_hook_contract(self):
        line = f"ExecStartPost={self.python} {self.old}/infra/secure_runtime_socket.py\n".encode()
        self.assertEqual(adapter.validate_hook_line(line,self.old,self.python),str(self.python))
        for bad in (line + line, line.replace(b"secure_runtime_socket.py", b"other.py"),
                    line.replace(b"\n", b" --extra\n")):
            with self.subTest(bad=bad), self.assertRaises((MigrationBlocked,RuntimeError)):
                adapter.validate_hook_line(bad,self.old,self.python)

    def test_unknown_exec_or_repeated_path_fails_closed(self):
        for bad in (self.data.replace(b"-m uvicorn",b"-m unknown"),
                    self.data+b"# "+str(self.old).encode(),
                    self.data.replace(b"ExecStart="+str(self.python).encode(),
                                      b"ExecStart=/usr/bin/env "+str(self.python).encode())):
            with self.subTest(bad=bad), self.assertRaises((MigrationBlocked,RuntimeError)):
                self.rewrite(bad)


if __name__=="__main__":
    unittest.main()
