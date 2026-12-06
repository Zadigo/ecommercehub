from utils import get_access_token, get_base64_credential, get_redis, login


def test_get_base64_credential():
    result = get_base64_credential()
    assert result is not None


async def test_login():
    await login()

    db = get_redis()
    state = db.exists("shopapi:token")
    assert state == 1


async def test_get_access_token():
    token = await get_access_token()
    assert token is not None
    assert isinstance(token, str)
