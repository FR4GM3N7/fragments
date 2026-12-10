function renderPhosphorSweep(ctx, width, height, data) {
  // Phosphor persistence decay
  ctx.fillStyle = 'rgba(7, 2, 0, 0.15)';
  ctx.fillRect(0, 0, width, height);
  
  ctx.beginPath();
  ctx.strokeStyle = '#ffb700';
  ctx.lineWidth = 1.8;
  ctx.shadowColor = '#ffb700';
  ctx.shadowBlur = 8;
  
  const slice = width / data.length;
  data.forEach((val, i) => {
    const y = (val / 255) * height;
    i === 0 ? ctx.moveTo(0, y) : ctx.lineTo(i * slice, y);
  });
  ctx.stroke();
}