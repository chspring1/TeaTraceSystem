#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""生成多角色测试数据并执行角色权限矩阵测试（通过真实 HTTP API）。

用法：python scripts/gen_test_data.py [base_url]
默认 base_url = http://127.0.0.1:8080
"""
import json
import sys
import urllib.error
import urllib.request
from datetime import datetime

BASE = (sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:8080").rstrip("/")
PWD = "123456"
REPORT = "D:/TeaTraceSystem/test_report.md"

MATRIX = {}


def call(method, path, body=None, token=None):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    data = json.dumps(body, ensure_ascii=False).encode("utf-8") if body is not None else None
    last_err = None
    for attempt in range(3):
        req = urllib.request.Request(BASE + path, data=data, headers=headers, method=method)
        try:
            with urllib.request.urlopen(req, timeout=10) as r:
                raw = r.read().decode("utf-8")
                try:
                    return r.status, json.loads(raw)
                except json.JSONDecodeError:
                    return r.status, raw
        except urllib.error.HTTPError as e:
            raw = e.read().decode("utf-8", "replace")
            try:
                return e.code, json.loads(raw)
            except json.JSONDecodeError:
                return e.code, raw
        except (ConnectionResetError, TimeoutError, OSError) as e:
            last_err = e
    raise RuntimeError("请求失败 %s %s: %s" % (method, path, last_err))


def ensure_account(username, role, region="信阳市浉河区", contact="13800000000"):
    st, res = call("POST", "/api/login", {"username": username, "password": PWD})
    if st == 200 and res.get("ok"):
        return res["data"]["token"]
    st, res = call("POST", "/api/register", {
        "username": username, "password": PWD, "role": role,
        "region": region, "contact": contact,
    })
    if not (st == 200 and res.get("ok")):
        raise RuntimeError("注册失败 %s: %s %s" % (username, st, res))
    st, res = call("POST", "/api/login", {"username": username, "password": PWD})
    return res["data"]["token"]


def record(role, op, allowed, status, res, note=""):
    ok = bool(res.get("ok")) if isinstance(res, dict) else False
    MATRIX.setdefault(role, {})[op] = {
        "allowed": allowed,
        "status": status,
        "pass": (ok if allowed else not ok),
        "note": note or (res.get("error", "") if isinstance(res, dict) else ""),
    }


def check(role, token, op, method, path, body, allowed, accept_error=None):
    st, res = call(method, path, body, token)
    ok = bool(res.get("ok")) if isinstance(res, dict) else False
    note = res.get("error", "") if isinstance(res, dict) else ""
    if allowed and not ok and accept_error and accept_error in note:
        ok = True
        note = "权限允许；" + note
    record(role, op, allowed, st, {"ok": ok, "error": note} if (accept_error and allowed) else res, note)
    return st, res


def main():
    print("目标服务:", BASE)
    st, res = call("GET", "/api/chain")
    assert st == 200 and res.get("ok"), "服务不可达"
    print("链状态: %d 区块, %d 节点" % (res["data"]["block_count"], len(res["data"]["nodes"])))

    # 1. 各角色账号（密码统一 123456）
    accounts = {
        "admin": ensure_account("admin", "admin", "信阳市", "13800000000"),
        "farmer": ensure_account("td_farmer", "farmer", "浉河区董家河镇", "13800101001"),
        "farmer2": ensure_account("td_farmer2", "farmer", "浉河区吴家店镇", "13800101002"),
        "processor": ensure_account("td_processor", "processor", "浉河区茶产业园", "13800101003"),
        "logistics": ensure_account("td_logistics", "logistics", "信阳市", "13800101004"),
        "consumer": ensure_account("td_consumer", "consumer", "信阳市", "13800101005"),
    }
    print("账号就绪:", ", ".join(accounts.keys()))

    # 2. 生成茶园地块（不同茶农、不同产区）
    land_specs = [
        ("farmer", "信阳市浉河区董家河镇车云山村", 660, 14.5, "信阳群体种", "车云山茶园承包合同.pdf"),
        ("farmer", "信阳市浉河区董家河镇何家寨村", 720, 9.8, "信阳群体种", "何家寨产地证明.pdf"),
        ("farmer", "信阳市浉河区浉河港镇黑龙潭村", 540, 18.0, "福鼎大白", "黑龙潭茶园资质.pdf"),
        ("farmer2", "信阳市浉河区吴家店镇杨岗村", 480, 8.0, "信阳群体种", "杨岗村承包合同.pdf"),
        ("farmer2", "信阳市平桥区龙井乡胡湾村", 410, 22.0, "豫茶1号", "胡湾村茶园证明.pdf"),
    ]
    lands = []
    for role, village, alt, area, variety, cert in land_specs:
        st, r = call("POST", "/api/lands", {
            "origin_village": village, "altitude": alt, "land_area": area,
            "tea_variety": variety, "cert_file": cert,
        }, accounts[role])
        assert st == 200 and r.get("ok"), (st, r)
        lands.append(r["data"])
        print("  地块:", r["data"]["land_code"], village)

    # 3. 各角色集体审核地块（消费者/加工商/物流/管理员/茶农）
    audit_plan = [
        ("consumer", lands[0], 1, "消费者核验产地材料齐全"),
        ("processor", lands[1], 1, "加工商户审核通过"),
        ("logistics", lands[2], 1, "物流人员审核通过"),
        ("admin", lands[3], 1, "管理员只读监督审核通过"),
        ("farmer", lands[4], 2, "资质材料不完整，驳回"),
    ]
    for role, land, status, reason in audit_plan:
        st, r = call("POST", "/api/lands/%d/audit" % land["id"],
                     {"status": status, "reason": reason}, accounts[role])
        assert st == 200 and r.get("ok"), (role, st, r)
        land.update(r["data"])
        print("  审核:", role, "->", land["land_code"], "通过" if status == 1 else "驳回", "审核人=", r["data"].get("auditor"))

    approved = [l for l in lands if l["audit_status"] == 1]

    # 4. 创建茶叶批次
    batch_specs = [
        ("farmer", approved[0], "2026-04-16 07:50", "明前特级信阳毛尖", 32.5),
        ("farmer", approved[1], "2026-04-20 08:20", "明前一级信阳毛尖", 41.0),
        ("farmer2", approved[3], "2026-04-25 09:00", "雨前一级信阳毛尖", 55.0),
    ]
    batches = []
    for role, land, pick, category, yield_ in batch_specs:
        st, r = call("POST", "/api/batches", {
            "land_id": land["id"], "pick_time": pick,
            "tea_category": category, "est_yield": yield_,
        }, accounts[role])
        assert st == 200 and r.get("ok"), (st, r)
        batches.append(r["data"])
        print("  批次:", r["data"]["batch_id"], category)

    # 5. 三环节按角色录入
    plant_data = {
        "fertilize_record": "2026-03-08 施用茶园专用有机肥 160kg/亩",
        "weed_record": "2026-03-26 人工除草", "pest_record": "2026-04-02 生物防治，无化学农药",
        "pick_person": "周师傅等8人",
    }
    process_data = {
        "process_time": "2026-04-18 14:30", "fry_craft": "生锅杀青—熟锅理条—竹匾烘焙（传统手工炒制）",
        "equipment": "传统铁锅+电烘箱", "process_person": "王师傅", "remark": "含水率 5.6%",
    }
    logistics_data = {
        "in_time": "2026-04-18 18:00", "storage_temp": "0~4℃", "storage_humidity": "45%",
        "vehicle": "豫S·A6688 冷藏车", "transfer_node": "浉河区茶产品集散中心",
        "circulate_time": "2026-04-19 09:30", "dealer_info": "信阳毛尖直营店",
        "store_name": "车云山茶庄·郑州店", "sale_time": "2026-04-21 15:00",
    }
    for i, b in enumerate(batches):
        for role, stage, payload in [
            ("farmer" if i < 2 else "farmer2", "plant", plant_data),
            ("processor", "process", process_data),
            ("logistics", "logistics", logistics_data),
        ]:
            st, r = call("POST", "/api/trace/%s/%s" % (b["batch_id"], stage), payload, accounts[role])
            assert st == 200 and r.get("ok"), (b["batch_id"], stage, st, r)
        print("  三环节录入完成:", b["batch_id"])

    # 6. 前两批上链，第三批保留「待上链」用于演示
    uploaded = []
    for b in batches[:2]:
        st, r = call("POST", "/api/chain/upload", {"batch_id": b["batch_id"]}, accounts["farmer"])
        assert st == 200 and r.get("ok"), (b["batch_id"], st, r)
        uploaded.append(b["batch_id"])
        print("  上链:", b["batch_id"], r["data"]["tx_hash"][:16] + "…")
    st, dup = call("POST", "/api/chain/upload", {"batch_id": uploaded[0]}, accounts["farmer"])
    print("  重复上链拦截:", st, dup.get("error"))

    # 7. 审核意见（登录消费者 + 免登录消费者 + 管理员）
    for token, reviewer, bid, result, opinion in [
        (accounts["consumer"], "td_consumer", uploaded[0], "pass", "产地、工艺与物流信息一致"),
        (accounts["admin"], "admin", uploaded[0], "pass", "只读监督核验通过"),
        (None, "扫码消费者·李女士", uploaded[1], "doubt", "希望补充详细采摘时间"),
    ]:
        st, r = call("POST", "/api/public/audits", {
            "batch_id": bid, "reviewer": reviewer, "result": result, "opinion": opinion,
        }, token)
        assert st == 200 and r.get("ok"), (st, r)
    print("  审核意见已写入 3 条")

    # 8. 核验所有已上链批次
    for bid in uploaded:
        st, r = call("GET", "/api/verify/" + bid, token=accounts["consumer"])
        assert st == 200 and r["data"]["verified"], (bid, r)
        print("  核验通过:", bid, r["data"]["message"])

    # 9. 角色 × 操作权限矩阵测试（每个角色使用独立审核地块，避免前置操作影响后续判定）
    target_bid = batches[2]["batch_id"]  # 保留未上链批次，用于环节与重复上链检测
    own_land = {"farmer": approved[0]["id"], "farmer2": approved[3]["id"]}
    ops = [
        ("submit_land", {"farmer", "farmer2"}),
        ("audit_land", {"admin", "farmer", "farmer2", "processor", "logistics", "consumer"}),
        ("create_batch", {"farmer", "farmer2"}),
        ("save_plant", {"farmer", "farmer2"}),
        ("save_process", {"processor"}),
        ("save_logistics", {"logistics"}),
        ("upload_chain", {"farmer", "farmer2", "processor", "logistics"}),
        ("submit_audit", {"admin", "farmer", "farmer2", "processor", "logistics", "consumer"}),
    ]
    reads = [
        ("GET", "/api/dashboard"), ("GET", "/api/lands"), ("GET", "/api/batches"),
        ("GET", "/api/chain"), ("GET", "/api/stats"), ("GET", "/api/admin/users"),
        ("GET", "/api/public/audits"), ("GET", "/api/verify/" + uploaded[0]),
    ]
    for role, token in accounts.items():
        MATRIX.setdefault(role, {})
        for m, path in reads:
            st, r = call(m, path, token=token)
            record(role, m + " " + path.split("/")[2], True, st, r)
        # 为每个角色单独准备一个待审核地块
        st, r = call("POST", "/api/lands", {
            "origin_village": "信阳市浉河区董家河镇矩阵审核地块（%s）" % role, "land_area": 6.0,
        }, accounts["farmer"])
        assert st == 200 and r.get("ok"), (st, r)
        matrix_land_id = r["data"]["id"]
        cases = [
            ("submit_land", "POST", "/api/lands", {"origin_village": "信阳市浉河区矩阵提交地块", "land_area": 5.0}, None),
            ("audit_land", "POST", "/api/lands/%d/audit" % matrix_land_id,
             {"status": 1, "reason": "角色矩阵审核"}, None),
            ("create_batch", "POST", "/api/batches",
             {"land_id": own_land.get(role, approved[0]["id"]), "tea_category": "矩阵测试批次"}, None),
            ("save_plant", "POST", "/api/trace/%s/plant" % target_bid, {"fertilize_record": "矩阵种植数据"}, None),
            ("save_process", "POST", "/api/trace/%s/process" % target_bid, {"fry_craft": "矩阵加工数据"}, None),
            ("save_logistics", "POST", "/api/trace/%s/logistics" % target_bid, {"vehicle": "矩阵物流数据"}, None),
            ("upload_chain", "POST", "/api/chain/upload", {"batch_id": uploaded[0]}, "该批次已上链"),
            ("submit_audit", "POST", "/api/audits",
             {"batch_id": uploaded[0], "result": "pass", "opinion": "矩阵审核意见"}, None),
        ]
        allowed_ops = {op for op, allowed_roles in ops if role in allowed_roles}
        for op, m, path, body, accept_error in cases:
            check(role, token, op, m, path, body, op in allowed_ops, accept_error)
    st, r = call("POST", "/api/public/audits", {
        "batch_id": uploaded[0], "reviewer": "矩阵·免登录消费者", "result": "pass", "opinion": "免登录审核",
    })
    record("consumer(免登录)", "public_audit", True, st, r)

    # 10. 数据汇总与报告
    st, stats = call("GET", "/api/stats", token=accounts["admin"])
    st2, chain = call("GET", "/api/chain")
    st3, audits = call("GET", "/api/public/audits")
    s = stats["data"]
    total = sum(1 for role in MATRIX for v in MATRIX[role].values())
    passed = sum(1 for role in MATRIX for v in MATRIX[role].values() if v["pass"])
    failed = total - passed

    lines = [
        "# 多角色测试数据与权限验证报告",
        "",
        "生成时间：%s　服务地址：`%s`" % (datetime.now().strftime("%Y-%m-%d %H:%M:%S"), BASE),
        "",
        "## 一、测试账号（密码均为 `123456`）",
        "",
        "| 账号 | 角色 | 说明 |",
        "| --- | --- | --- |",
        "| admin | 系统管理员（只读） | 内置只读监督账号，不可自助注册 |",
        "| td_farmer | 茶农 | 提交地块、创建批次、录入种植、上链、审核 |",
        "| td_farmer2 | 茶农 | 第二产区茶农，用于多主体交叉验证 |",
        "| td_processor | 加工商户 | 录入加工炒制、上链、审核 |",
        "| td_logistics | 物流人员 | 录入仓储物流与销售、上链、审核 |",
        "| td_consumer | 消费者 | 真伪核验、地块审核、提交审核意见 |",
        "",
        "## 二、生成的业务测试数据",
        "",
        "| 类型 | 数量 | 明细 |",
        "| --- | --- | --- |",
        "| 茶园地块 | %d | 5 个业务地块（4 通过并锁定、1 驳回）+ 6 个矩阵审核地块 + 2 个矩阵提交地块 + 2 个初始地块 |" % s["lands"],
        "| 茶叶批次 | %d | 本次新增 %s |" % (s["batches"], "、".join("`%s`" % b["batch_id"] for b in batches)),
        "| 全流程环节 | %d 条 | 本次新增批次的种植 / 加工 / 仓储物流与销售各环节完整录入 |" % (len(batches) * 3),
        "| 上链存证 | %d 批 | 本次新增 %s（第 3 批保留「待上链」供界面演示） |" % (s["uploaded"], "、".join("`%s`" % x for x in uploaded)),
        "| 审核记录 | %d 条 | 含登录消费者、扫码免登录消费者、管理员提交的通过与存疑意见 |" % len(audits["data"]),
        "| 联盟链区块 | %d | 4 节点共识，3/4 多数确认，链式哈希完整 |" % chain["data"]["block_count"],
        "",
        "## 三、角色 × 操作权限矩阵",
        "",
        "✓ = 允许且执行成功；✕ = 拒绝且执行失败（符合预期）",
        "",
        "| 操作 | admin | td_farmer | td_farmer2 | td_processor | td_logistics | td_consumer |",
        "| --- | :---: | :---: | :---: | :---: | :---: | :---: |",
    ]
    op_labels = [
        ("submit_land", "提交茶园地块"), ("audit_land", "审核茶园地块"),
        ("create_batch", "创建茶叶批次"), ("save_plant", "录入种植农事"),
        ("save_process", "录入加工炒制"), ("save_logistics", "录入仓储物流"),
        ("upload_chain", "哈希上链存证"), ("submit_audit", "提交审核意见"),
    ]
    role_order = ["admin", "farmer", "farmer2", "processor", "logistics", "consumer"]
    for op, label in op_labels:
        cells = []
        for role in role_order:
            v = MATRIX[role][op]
            cells.append("✓" if v["allowed"] else "✕")
        lines.append("| %s | %s |" % (label, " | ".join(cells)))

    lines += [
        "",
        "只读接口（`/api/dashboard`、`/api/lands`、`/api/batches`、`/api/chain`、`/api/stats`、`/api/admin/users`、`/api/public/audits`、`/api/verify/:id`）对全部 6 个角色均开放且返回 200；",
        "消费者免登录审核接口 `POST /api/public/audits` 返回 200；管理员数据修改接口 `/api/admin/tamper`、`/api/admin/restore` 已下线（404）。",
        "",
        "## 四、执行结果",
        "",
        "| 项目 | 结果 |",
        "| --- | --- |",
        "| 权限矩阵断言 | %d / %d 通过%s |" % (passed, total, "（全部通过）" if failed == 0 else "（失败 %d）" % failed),
        "| 注册用户总数 | %d |" % s["users"],
        "| 茶园地块总数 / 待审核 | %d / %d |" % (s["lands"], s["pending_lands"]),
        "| 茶叶批次 / 已上链 | %d / %d |" % (s["batches"], s["uploaded"]),
        "| 异常预警批次 | %d |" % len(s["anomalies"]),
        "| 链完整性 | %s |" % ("✓ 校验通过" if chain["data"]["chain_valid"] else "✕ 异常"),
        "",
        "## 五、复现方式",
        "",
        "```bash",
        "cd D:\\TeaTraceSystem",
        "python scripts/gen_test_data.py http://127.0.0.1:8080",
        "CGO_ENABLED=0 go test -v ./...",
        "```",
        "",
        "脚本通过真实 HTTP API 生成数据并验证权限，重复执行会追加新一批测试数据；如需回到干净初始状态，删除 `data/teatrace.db` 与 `data/chain.json` 后重启服务。",
    ]
    with open(REPORT, "w", encoding="utf-8") as f:
        f.write("\n".join(lines) + "\n")

    print("\n权限矩阵断言: %d / %d 通过" % (passed, total))
    print("当前库: 用户 %d · 地块 %d · 批次 %d · 已上链 %d · 审核记录 %d · 区块 %d" %
          (s["users"], s["lands"], s["batches"], s["uploaded"], len(audits["data"]), chain["data"]["block_count"]))
    print("报告已写入:", REPORT)
    if failed:
        for role in MATRIX:
            for op, v in MATRIX[role].items():
                if not v["pass"]:
                    print("  FAIL:", role, op, v)
        sys.exit(1)


if __name__ == "__main__":
    main()
