import json
from pathlib import Path

VALUES = json.loads((Path(__file__).parents[2] / "spec" / "values.json").read_text(encoding="utf-8"))
