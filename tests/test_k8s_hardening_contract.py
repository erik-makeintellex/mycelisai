from pathlib import Path

CHART_DIR = Path(__file__).resolve().parents[1] / "charts" / "mycelis-core"


def test_searxng_chart_has_no_plaintext_secret_or_latest_tag():
    values = (CHART_DIR / "values.yaml").read_text(encoding="utf-8")
    tmpl = (CHART_DIR / "templates" / "searxng-deployment.yaml").read_text(encoding="utf-8")

    assert "mycelis-k8s-searxng-search-secret" not in tmpl
    assert "searxng/searxng:latest" not in tmpl
    assert "searxng/searxng:latest" not in values
    assert "secretKeyRef:" in tmpl
    assert "allowPrivilegeEscalation: false" in tmpl
    assert "readinessProbe:" in tmpl
    assert "livenessProbe:" in tmpl


def test_interface_chart_enforces_security_context_resources_and_probes():
    tmpl = (CHART_DIR / "templates" / "interface-deployment.yaml").read_text(encoding="utf-8")

    assert "serviceAccountName:" in tmpl
    assert "runAsNonRoot: true" in tmpl
    assert "runAsUser: 1001" in tmpl
    assert "allowPrivilegeEscalation: false" in tmpl
    assert "resources:" in tmpl
    assert "readinessProbe:" in tmpl
    assert "livenessProbe:" in tmpl


def test_network_policy_covers_core_interface_and_searxng_workloads():
    netpol = (CHART_DIR / "templates" / "network-policy.yaml").read_text(encoding="utf-8")

    assert "name: {{ .Chart.Name }}-iron-dome" in netpol
    assert "name: {{ .Chart.Name }}-interface-netpol" in netpol
    assert "name: {{ .Chart.Name }}-searxng-netpol" in netpol
    assert "restrictCoreIngress" in netpol
    assert "externalEgressCidrs" in netpol
    assert "app: {{ .Chart.Name }}-searxng" in netpol


def test_v7_v8_migrations_have_matching_down_rollbacks():
    migrations_dir = Path(__file__).resolve().parents[1] / "core" / "migrations"
    missing_downs = []
    for up_file in sorted(migrations_dir.glob("*.up.sql")):
        prefix = up_file.name.split("_", 1)[0]
        if prefix.isdigit() and int(prefix) >= 20:
            down_file = up_file.with_name(up_file.name.replace(".up.sql", ".down.sql"))
            if not down_file.exists():
                missing_downs.append(down_file.name)
    assert not missing_downs, f"Missing .down.sql rollback migrations: {missing_downs}"


def test_k8s_helpers_forwards_searxng_secret_from_env():
    helpers = (Path(__file__).resolve().parents[1] / "ops" / "k8s_helpers.py").read_text(encoding="utf-8")
    assert "MYCELIS_SEARXNG_SECRET" in helpers
    assert "--set-string searxng.secret=" in helpers
