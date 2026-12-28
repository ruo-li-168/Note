# -*- coding: utf-8 -*-
"""批量拉取 HHY 文件夹下的全部文档为 Markdown。

- 递归枚举：团队文档/服务端/门户组/技术方案/工作台/HHY（群组盘 drive 2269948002）
- 目录结构：按 HHY 子文件夹镜像到 wps/需求、wps/流程、wps/AICR、wps/缺陷（可更深）
- 文件命名：与原文档标题一致（去掉原扩展名，加 .md）
- 图片：wps-doc export --save-images 落到文档旁 images/ 后统一搬到 wps/笔记图片/，
  并把 Markdown 引用改写为相对 笔记图片/ 的路径
- 可重跑：目标 md 已存在则跳过导出（图片搬运/引用改写仍会补做）；失败逐条记清单不中断
用法：python _pull_hhy.py [--dry-run]
"""
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
from pathlib import Path
from urllib.parse import urlparse

sys.stdout.reconfigure(encoding="utf-8", errors="replace")
sys.stderr.reconfigure(encoding="utf-8", errors="replace")

SKILL_ROOT = r"C:\Users\wps\.cursor\skills\wps365-skill"
sys.path.insert(0, SKILL_ROOT)

from wpsv7client import WpsV7Client  # noqa: E402
from wpsv7client.drive import list_files  # noqa: E402

DRIVE_ID = "2269948002"
HHY_ID = "AJvRjr8wE1Mkxjm46tGVrxfnKx5GJpNLf"
VAULT_WPS = Path(r"D:\OneDrive\个人知识库\wps")
IMG_DIR = VAULT_WPS / "笔记图片"
DRY_RUN = "--dry-run" in sys.argv

client = WpsV7Client()


def list_all(parent_id: str) -> list:
    items, token = [], None
    while True:
        resp = list_files(drive_id=DRIVE_ID, parent_id=parent_id, page_size=100,
                          page_token=token, client=client)
        data = resp.get("data") or {}
        items.extend(data.get("items") or resp.get("items") or [])
        token = data.get("next_page_token") or resp.get("next_page_token")
        if not token:
            return items


def enumerate_files(parent_id: str, rel: Path, out: list) -> None:
    for it in list_all(parent_id):
        name = it.get("name") or ""
        if it.get("type") == "folder":
            enumerate_files(it["id"], rel / name, out)
        else:
            out.append({"id": it["id"], "name": name, "link_id": it.get("link_id"),
                        "size": it.get("size", 0), "rel_dir": rel})


def md_filename(name: str, used: dict) -> str:
    stem = re.sub(r"\.(otl|docx|doc|pptx|ppt|pdf|xlsx|xls|ksheet|dbt|md)$", "", name, flags=re.I)
    stem = re.sub(r'[\\/:*?"<>|]', "_", stem).strip().rstrip(".")
    if not stem:
        stem = "未命名"
    candidate, n = stem, 1
    while candidate.lower() in used:
        n += 1
        candidate = f"{stem}（{n}）"
    used.add(candidate.lower())
    return candidate + ".md"


def wps_doc_cmd() -> list:
    # 直接走 node + cli.js，避开 Windows .cmd 转发对带空格/括号参数的引号问题
    exe = shutil.which("wps-doc.cmd") or shutil.which("wps-doc") or ""
    node = shutil.which("node") or "node"
    if exe:
        cli_js = Path(exe).resolve().parent / "node_modules" / "@wps-agent" / "core" / "dist" / "cli.js"
        if cli_js.is_file():
            return [node, str(cli_js)]
    if exe.lower().endswith(".cmd"):
        return ["cmd", "/c", exe]
    return [exe or "wps-doc"]


def sha256(p: Path) -> str:
    return hashlib.sha256(p.read_bytes()).hexdigest()


def move_images(md_dir: Path) -> dict:
    """把 md_dir/images 下的图片搬到笔记图片/，返回 {原文件名: 最终文件名}。"""
    src_dir = md_dir / "images"
    mapping = {}
    if not src_dir.is_dir():
        return mapping
    IMG_DIR.mkdir(parents=True, exist_ok=True)
    for img in sorted(src_dir.iterdir()):
        if not img.is_file():
            continue
        dest = IMG_DIR / img.name
        if dest.exists():
            if sha256(img) == sha256(dest):
                img.unlink()
                mapping[img.name] = dest.name
                continue
            dest = IMG_DIR / f"{img.stem}_{sha256(img)[:8]}{img.suffix}"
            if dest.exists() and sha256(img) == sha256(dest):
                img.unlink()
                mapping[img.name] = dest.name
                continue
        shutil.move(str(img), str(dest))
        mapping[img.name] = dest.name
    try:
        if src_dir.is_dir() and not any(src_dir.iterdir()):
            src_dir.rmdir()
    except OSError:
        pass
    return mapping


def rewrite_refs(md_path: Path, md_dir: Path, mapping: dict) -> int:
    if not mapping:
        return 0
    text = md_path.read_text(encoding="utf-8")
    changed = 0

    def new_ref(old_url: str):
        base = urlparse(old_url.strip("<>")).path.rsplit("/", 1)[-1]
        if base not in mapping:
            return None
        rel = os.path.relpath(IMG_DIR / mapping[base], md_dir)
        return Path(rel).as_posix()

    def sub_md(m):
        nonlocal changed
        nr = new_ref(m.group(2))
        if nr and nr != m.group(2):
            changed += 1
            return f"{m.group(1)}{nr}{m.group(3)}"
        return m.group(0)

    def sub_html(m):
        nonlocal changed
        nr = new_ref(m.group(2))
        if nr and nr != m.group(2):
            changed += 1
            return f"{m.group(1)}{nr}{m.group(3)}"
        return m.group(0)

    text = re.sub(r"(!\[[^\]]*\]\()([^)\s]+)(\))", sub_md, text)
    text = re.sub(r"(<img[^>]+src=[\"'])([^\"']+)([\"'])", sub_html, text)
    if changed:
        md_path.write_text(text, encoding="utf-8")
    return changed


def main() -> None:
    files = []
    enumerate_files(HHY_ID, Path("."), files)
    print(f"枚举完成：共 {len(files)} 个文件", flush=True)
    by_dir = {}
    for f in files:
        by_dir[str(f["rel_dir"])] = by_dir.get(str(f["rel_dir"]), 0) + 1
    for d, n in sorted(by_dir.items()):
        print(f"  {d}: {n}", flush=True)
    if DRY_RUN:
        for f in files:
            print(f"  [{f['rel_dir']}] {f['name']} ({f['size']} bytes)")
        return

    IMG_DIR.mkdir(parents=True, exist_ok=True)
    used_by_dir: dict = {}
    wps_cmd = wps_doc_cmd()
    ok, skipped, failures = 0, 0, []

    for i, f in enumerate(files, 1):
        md_dir = VAULT_WPS / f["rel_dir"]
        md_dir.mkdir(parents=True, exist_ok=True)
        # 文件名按枚举顺序确定性分配（同名第 2 篇起加（2）（3）…），保证续跑时与已拉文件一一对应
        used = used_by_dir.setdefault(str(md_dir), set())
        fname = md_filename(f["name"], used)
        target = md_dir / fname
        label = f"[{i}/{len(files)}] {f['rel_dir'] / fname}"

        if target.exists() and target.stat().st_size > 0:
            mapping = move_images(md_dir)
            rewrite_refs(target, md_dir, mapping)
            skipped += 1
            print(f"{label} -> 跳过（已存在，图片 {len(mapping)}）", flush=True)
            continue

        try:
            proc = subprocess.run(
                wps_cmd + ["export", f["id"], "-o", str(target), "--save-images"],
                cwd=str(md_dir), capture_output=True, text=True,
                encoding="utf-8", errors="replace", timeout=120,
            )
        except Exception as e:
            failures.append({"file": f["name"], "id": f["id"], "error": str(e)})
            print(f"{label} -> 失败（启动错误：{e}）", flush=True)
            continue

        if proc.returncode != 0 or not target.exists() or target.stat().st_size == 0:
            err = (proc.stderr or proc.stdout or "").strip().splitlines()
            failures.append({"file": f["name"], "id": f["id"],
                             "error": err[-1][:300] if err else f"exit={proc.returncode}"})
            print(f"{label} -> 失败（{failures[-1]['error']}）", flush=True)
            continue

        mapping = move_images(md_dir)
        n_changed = rewrite_refs(target, md_dir, mapping)
        ok += 1
        print(f"{label} -> 成功（图片 {len(mapping)}，改引用 {n_changed}）", flush=True)

    summary = {"total": len(files), "exported": ok, "skipped": skipped,
               "failed": len(failures), "failures": failures}
    (VAULT_WPS / "pull_log.json").write_text(
        json.dumps(summary, ensure_ascii=False, indent=2), encoding="utf-8")
    print(f"PULL_SUMMARY total={len(files)} exported={ok} skipped={skipped} failed={len(failures)}", flush=True)


if __name__ == "__main__":
    main()
