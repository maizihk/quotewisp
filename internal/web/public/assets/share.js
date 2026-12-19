(function () {
	'use strict';

	var trigger = document.getElementById('share-btn');
	var dialog = document.getElementById('share-dialog');
	if (!trigger || !dialog || typeof dialog.showModal !== 'function') return;

	var quote = document.getElementById('random-content');
	var attribution = document.getElementById('random-meta');
	var close = document.getElementById('share-close');
	var preview = document.getElementById('share-preview');
	var canvas = document.getElementById('share-image');
	var download = document.getElementById('share-download');
	var nativeShare = document.getElementById('share-native');
	var message = document.getElementById('share-message');
	var brand = dialog.dataset.siteName;
	var englishBrand = dialog.dataset.siteEnglishName;
	var domain = window.location.host;
	if (dialog.dataset.publicOrigin) {
		try { domain = new URL(dialog.dataset.publicOrigin).host; } catch (error) { /* Use the current host. */ }
	}

	var imageWidth = 1080;
	var margin = 116;
	var textWidth = imageWidth - margin * 2;
	var maxImageHeight = 3900;
	var serif = '"Songti SC", "STSong", SimSun, "Noto Serif CJK SC", Georgia, serif';
	var sans = 'system-ui, "PingFang SC", "Microsoft YaHei", sans-serif';
	var brown = '#3d2b22';
	var muted = '#765748';
	var accent = '#92503c';
	var lineColor = '#cbb396';
	var segmenter = typeof Intl.Segmenter === 'function' ? new Intl.Segmenter('zh-CN', { granularity: 'grapheme' }) : null;
	var opening = '([{（［｛〈《「『【〔〖“‘';
	var closing = ')]}）］｝〉》」』】〕〗”’、，。！？：；,.!?;:％%…';
	var clauseEnd = '、，。！？：；,.!?;:…';
	var latinWord = /^[A-Za-z0-9_'-]$/;
	var renderNumber = 0;
	var imageURL = '';
	var shareFile = null;

	function glyphs(text) {
		return segmenter ? Array.from(segmenter.segment(text), function (part) { return part.segment; }) : Array.from(text);
	}

	function canBreakBefore(letters, index) {
		var before = letters[index - 1];
		var after = letters[index];
		return !opening.includes(before) && !closing.includes(after) && !(latinWord.test(before) && latinWord.test(after));
	}

	function balancedBreak(context, letters, start, lastFit, width, fallback) {
		var remainingWidth = context.measureText(letters.slice(start).join('')).width;
		var lineCount = Math.max(2, Math.ceil(remainingWidth / width));
		var ideal = remainingWidth / lineCount;
		var score = Infinity;
		for (var end = start + 1; end <= lastFit; end += 1) {
			if (!canBreakBefore(letters, end)) continue;
			var tailWidth = context.measureText(letters.slice(end).join('')).width;
			if (tailWidth > (lineCount - 1) * width) continue;
			var headWidth = context.measureText(letters.slice(start, end).join('')).width;
			var punctuation = clauseEnd.includes(letters[end - 1]);
			var candidate = Math.abs(headWidth - ideal) - (punctuation ? width * .16 : 0);
			if (candidate < score) {
				score = candidate;
				fallback = end;
			}
		}
		return fallback;
	}

	function wrap(context, text, width, balance) {
		var lines = [];
		text.replace(/\r\n?|[\u2028\u2029]/g, '\n').replace(/\t/g, '    ').split('\n').forEach(function (paragraph) {
			var letters = glyphs(paragraph);
			var start = 0;
			if (!letters.length) lines.push('');
			while (start < letters.length) {
				var end = start + 1;
				var line = letters[start];
				while (end < letters.length && context.measureText(line + letters[end]).width <= width) {
					line += letters[end];
					end += 1;
				}
				if (end < letters.length) {
					var lastFit = end;
					var breakAt = end;
					while (breakAt > start + 1 && !canBreakBefore(letters, breakAt)) breakAt -= 1;
					if (canBreakBefore(letters, breakAt)) end = breakAt;
					if (balance) end = balancedBreak(context, letters, start, lastFit, width, end);
					line = letters.slice(start, end).join('');
				}
				lines.push(line);
				start = end;
			}
		});
		return lines;
	}

	function textBlock(context, value, width, font, lineHeight, balance) {
		context.font = font;
		var lines = value ? wrap(context, value, width, balance) : [];
		return { lines: lines, font: font, lineHeight: lineHeight, height: lines.length * lineHeight };
	}

	function drawText(context, block, x, y, color, alignment) {
		context.font = block.font;
		context.fillStyle = color;
		context.textAlign = alignment || 'left';
		context.textBaseline = 'top';
		block.lines.forEach(function (line, index) {
			context.fillText(line, x, y + index * block.lineHeight);
		});
	}

	function rule(context, x1, x2, y, color) {
		context.fillStyle = color;
		context.fillRect(x1, y, x2 - x1, 1.5);
	}

	function drawPaper(context, height) {
		var paper = context.createLinearGradient(0, 0, imageWidth, height);
		paper.addColorStop(0, '#f8ebd6');
		paper.addColorStop(0.48, '#fcf6ea');
		paper.addColorStop(1, '#ecd9bf');
		context.fillStyle = paper;
		context.fillRect(0, 0, imageWidth, height);

		var light = context.createRadialGradient(155, 165, 0, 155, 165, 900);
		light.addColorStop(0, '#fffbed');
		light.addColorStop(1, 'rgba(255, 251, 237, 0)');
		context.fillStyle = light;
		context.fillRect(0, 0, imageWidth, height);

		// A fixed seed gives the preview and every export the same paper grain.
		context.fillStyle = 'rgba(123, 85, 55, 0.16)';
		var seed = 19;
		for (var i = 0; i < height * 3; i += 1) {
			seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0;
			var x = seed % imageWidth;
			seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0;
			context.fillRect(x, seed % height, 1, 1);
		}

		context.lineWidth = 1.5;
		context.strokeStyle = lineColor;
		context.strokeRect(42, 42, imageWidth - 84, height - 84);
		context.strokeStyle = '#e0cbb0';
		context.strokeRect(51, 51, imageWidth - 102, height - 102);

		var right = imageWidth - margin;
		rule(context, margin, right - 79, 144, lineColor);
		rule(context, margin, margin + 66, 144, accent);
		context.fillStyle = accent;
		context.beginPath();
		context.moveTo(right - 33, 128);
		context.lineTo(right - 16, 145);
		context.lineTo(right - 33, 162);
		context.lineTo(right - 50, 145);
		context.closePath();
		context.fill();
		context.fillStyle = '#fbf3e5';
		context.fillRect(right - 36, 142, 6, 6);
	}

	function drawImage(value, detail) {
		var context = canvas.getContext('2d', { alpha: false });
		if (!context) throw new Error('Canvas is unavailable');

		var length = Array.from(value).length;
		var fontSize = length > 420 ? 40 : length > 170 ? 46 : length > 72 ? 54 : length > 28 ? 64 : 78;
		var font = '500 ' + fontSize + 'px ' + serif;
		var lineHeight = Math.round(fontSize * 1.55);
		var credits = textBlock(context, detail, textWidth - 46, '400 28px ' + sans, 43);
		var name = textBlock(context, brand, 493, '600 44px ' + serif, 62);
		var english = textBlock(context, englishBrand.toUpperCase(), 493, '600 21px ' + sans, 31);
		var host = textBlock(context, domain, 315, '500 23px ' + sans, 35);
		var footerHeight = Math.max(name.height + english.height, host.height);
		var fixedHeight = 460 + credits.height + footerHeight;

		var columns = 1;
		var gap = 34;
		var width = textWidth;
		var text = textBlock(context, value, width, font, lineHeight, length <= 28);
		var rows = text.lines.length;
		// Keep authored line breaks even when a sentence is tall enough to exceed mobile canvas limits.
		while (fixedHeight + rows * lineHeight > maxImageHeight && columns < 8) {
			columns += 1;
			width = (textWidth - (columns - 1) * gap) / columns;
			text = textBlock(context, value, width, font, lineHeight);
			rows = Math.ceil(text.lines.length / columns);
		}

		var naturalHeight = fixedHeight + rows * lineHeight;
		var height = Math.max(1120, naturalHeight);
		var scale = Math.min(1, maxImageHeight / height);
		canvas.width = Math.floor(imageWidth * scale);
		canvas.height = Math.floor(height * scale);
		context.scale(scale, scale);
		drawPaper(context, height);

		var textTop = 246 + Math.round((height - naturalHeight) * 0.46);
		context.font = '154px Georgia, serif';
		context.fillStyle = '#b17757';
		context.textBaseline = 'top';
		context.fillText('“', margin - 10, textTop - 102);
		for (var column = 0; column < columns; column += 1) {
			var x = margin + column * (width + gap);
			var first = column * rows;
			var block = { font: font, lineHeight: lineHeight, lines: text.lines.slice(first, first + rows) };
			drawText(context, block, x, textTop, brown);
		}
		drawText(context, credits, imageWidth - margin, textTop + rows * lineHeight + 27, muted, 'right');

		var footerTop = height - footerHeight - 107;
		rule(context, margin, imageWidth - margin, footerTop - 30, lineColor);
		drawText(context, name, margin, footerTop, accent);
		drawText(context, english, margin, footerTop + name.height, muted);
		drawText(context, host, imageWidth - margin, footerTop + footerHeight - host.height, muted, 'right');
	}

	function showMessage(value) {
		message.hidden = !value;
		message.textContent = value;
	}

	function clearImage() {
		if (imageURL) URL.revokeObjectURL(imageURL);
		imageURL = '';
		shareFile = null;
		download.removeAttribute('href');
		download.hidden = true;
		nativeShare.hidden = true;
		nativeShare.disabled = false;
		preview.hidden = true;
		canvas.width = 1;
		canvas.height = 1;
	}

	function makeShareFile(blob) {
		if (typeof navigator.share !== 'function' || typeof navigator.canShare !== 'function' || typeof File !== 'function') return null;
		try {
			var file = new File([blob], download.download, { type: 'image/png' });
			return navigator.canShare({ files: [file] }) ? file : null;
		} catch (error) {
			return null;
		}
	}

	trigger.addEventListener('click', function () {
		if (trigger.disabled || dialog.open) return;
		var value = quote.textContent;
		var detail = attribution.textContent;
		if (!value.trim()) return;

		renderNumber += 1;
		var thisRender = renderNumber;
		clearImage();
		showMessage('正在生成图片…');
		dialog.showModal();
		try {
			drawImage(value, detail);
			canvas.setAttribute('aria-label', detail ? value + '\n' + detail : value);
			preview.hidden = false;
			preview.scrollTop = 0;
			canvas.toBlob(function (blob) {
				if (!dialog.open || thisRender !== renderNumber) return;
				if (!blob) {
					showMessage('图片保存失败，请关闭后重试。');
					return;
				}
				imageURL = URL.createObjectURL(blob);
				download.href = imageURL;
				download.hidden = false;
				shareFile = makeShareFile(blob);
				nativeShare.hidden = !shareFile;
				showMessage('');
			}, 'image/png');
		} catch (error) {
			showMessage('图片生成失败，请关闭后重试。');
		}
	});

	close.addEventListener('click', function () { dialog.close(); });
	dialog.addEventListener('click', function (event) {
		if (event.target === dialog) dialog.close();
	});
	dialog.addEventListener('close', function () {
		if (dialog.open) return;
		clearImage();
		trigger.focus();
	});
	nativeShare.addEventListener('click', async function () {
		if (!shareFile || nativeShare.disabled) return;
		var thisRender = renderNumber;
		nativeShare.disabled = true;
		showMessage('');
		try {
			await navigator.share({ files: [shareFile] });
		} catch (error) {
			if (dialog.open && thisRender === renderNumber && error.name !== 'AbortError') showMessage('系统分享失败，可以保存图片后分享。');
		} finally {
			if (dialog.open && thisRender === renderNumber) nativeShare.disabled = false;
		}
	});
})();
