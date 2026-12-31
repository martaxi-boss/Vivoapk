"""Forward the disposable local stage's stdin directly to the Node driver."""
from pathlib import Path
import os
import sys
os.execvp("node", ["node", str(Path(__file__).with_name("player.cjs")), *sys.argv[1:]])
