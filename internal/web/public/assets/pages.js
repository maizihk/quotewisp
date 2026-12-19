(function () {
	'use strict';

	async function copyExample(code) {
		if (navigator.clipboard) {
			try {
				await navigator.clipboard.writeText(code.textContent);
				return true;
			} catch (error) {
				// The clipboard API may be blocked even when the browser exposes it.
			}
		}

		const selection = window.getSelection();
		if (!selection) return false;
		const range = document.createRange();
		range.selectNodeContents(code);
		selection.removeAllRanges();
		selection.addRange(range);
		try {
			if (!document.execCommand('copy')) return false;
			selection.removeAllRanges();
			return true;
		} catch (error) {
			return false;
		}
	}

	for (const example of document.querySelectorAll('[data-example]')) {
		const button = example.querySelector('[data-copy-example]');
		const code = example.querySelector('pre code');
		const status = example.querySelector('[data-copy-status]');
		button.addEventListener('click', async function () {
			status.textContent = '';
			status.textContent = await copyExample(code) ? '已复制' : '请手动复制';
		});
		button.hidden = false;
	}

	const apiForm = document.querySelector('[data-api-form]');
	if (apiForm && typeof fetch === 'function') {
		const result = document.querySelector('[data-api-result]');
		const path = apiForm.querySelector('[data-api-path]');
		const status = result.querySelector('[data-api-status]');
		const responseBlock = result.querySelector('[data-api-response]');
		const responseCode = responseBlock.querySelector('code');
		const send = apiForm.querySelector('button[type="submit"]');
		apiForm.addEventListener('submit', async function (event) {
			event.preventDefault();
			if (send.disabled) return;
			const query = new URLSearchParams();
			for (const [name, value] of new FormData(apiForm)) {
				if (value !== '') query.set(name, value);
			}
			const search = query.toString();
			const url = search ? '/api/v1?' + search : '/api/v1';
			path.textContent = 'GET ' + url;
			send.disabled = true;
			responseBlock.hidden = true;
			result.hidden = false;
			status.textContent = '请求中…';
			try {
				const response = await fetch(url, {
					credentials: 'omit',
					redirect: 'error',
					headers: { Accept: 'application/json, application/problem+json' },
				});
				try {
					responseCode.textContent = JSON.stringify(await response.json(), null, 2);
					responseBlock.hidden = false;
					responseBlock.scrollTop = 0;
					status.textContent = 'HTTP ' + response.status;
				} catch (error) {
					status.textContent = 'HTTP ' + response.status + ' · 无法读取 JSON 响应';
				}
			} catch (error) {
				status.textContent = '请求失败，请稍后重试。';
			} finally {
				send.disabled = false;
			}
		});
		apiForm.hidden = false;
	}

	const content = document.getElementById('submission-content');
	if (content) {
		const counter = document.querySelector('[data-content-limit]');
		const hint = document.getElementById('submission-content-limit');
		const limit = Number(counter.dataset.contentLimit);

		function updateCount() {
			// An HTML form submits textarea line breaks as CRLF.
			const length = Array.from(content.value.replace(/\n/g, '\r\n')).length;
			const overLimit = length > limit;
			counter.textContent = length + ' / ' + limit + ' 字';
			counter.classList.toggle('is-over-limit', overLimit);
			content.setCustomValidity(overLimit ? '内容最多可填写 ' + limit + ' 个字符。' : '');
		}

		content.addEventListener('input', updateCount);
		window.addEventListener('pageshow', updateCount);
		updateCount();
		hint.hidden = true;
		counter.hidden = false;
	}
})();
