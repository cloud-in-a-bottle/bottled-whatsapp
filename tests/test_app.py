import httpx
from openhost_test_harness import OpenhostStack
from playwright.sync_api import Page
from playwright.sync_api import expect


def test_health_endpoint(stack: OpenhostStack) -> None:
    response = httpx.get(f"{stack.app_url}/health")
    assert response.status_code == 200
    assert response.json() == {"status": "ok"}


def test_state_before_login(stack: OpenhostStack) -> None:
    state = stack.owner_session.get(f"{stack.url}/api/state").json()
    assert state["account"] == {"logged_in": False, "state": "LOGGED_OUT"}
    assert {f["id"] for f in state["login_flows"]} == {"qr", "phone"}
    assert state["login_step"] is None


def test_no_qr_without_login(stack: OpenhostStack) -> None:
    response = stack.owner_session.get(f"{stack.url}/api/login/qr")
    assert response.status_code == 404


def test_setup_page_offers_linking(stack: OpenhostStack, page: Page) -> None:
    # Starting a login would connect to WhatsApp, so this only checks the choices are offered.
    stack.playwright_login(page)
    page.goto(stack.url)
    expect(page.get_by_role("heading", name="Log in to WhatsApp")).to_be_visible()
    expect(page.get_by_role("button", name="Scan a QR code")).to_be_visible()
    expect(page.get_by_role("button", name="Link with phone number")).to_be_visible()
