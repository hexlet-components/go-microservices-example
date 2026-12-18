"""Check the contents of the actual student downloads, including the test bundle."""
import json
import tarfile
import zipfile
from pathlib import Path

root = Path(__file__).resolve().parents[1]
manifest = json.loads((root / 'archives.json').read_text())
lessons = {item['lesson'] for item in manifest['archives']}
assert lessons == {p.name for p in (root / 'examples').iterdir() if p.is_dir() and p.name != 'intro'}
assert len({a['file'] for a in manifest['archives']}) == len(manifest['archives'])

for item in manifest['archives']:
    path = root / 'dist' / item['file']
    prefix = item['prefix'] + '/'
    config = prefix + 'mise.toml'
    if item['format'] == 'zip':
        with zipfile.ZipFile(path) as archive:
            names = archive.namelist()
            content = archive.read(config)
    else:
        with tarfile.open(path, 'r:gz') as archive:
            names = archive.getnames()
            content = archive.extractfile(config).read()
    for name in names:
        assert name.startswith(prefix), name
        assert not {'..', '.lab', '.bin', '.tools', 'local.env', 'certs'}.intersection(Path(name).parts), name
    assert prefix + 'README.md' in names, path
    assert b'[tasks.test]' in content, path
    assert b'../../../' not in content, path
    if b'lab.sh' in content:
        assert prefix + 'lab.sh' in names, path
    if item['lesson'] == 'microservice-testing':
        for module in manifest['test_bundle']:
            assert prefix + module + '/go.mod' in names, module
    else:
        assert prefix + 'go.mod' in names, path

print(f"Verified {len(manifest['archives'])} archives for {len(lessons)} lessons.")
