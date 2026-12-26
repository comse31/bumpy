#version 140

in mediump vec2 var_texcoord0;

out vec4 out_fragColor;

uniform fs_uniforms
{
    mediump vec4 tint;
    // x — время анимации в секундах (плавное колыхание пламени)
    mediump vec4 anim_time;
};

uniform mediump sampler2D texture_sampler;

void main()
{
    // Горящая платформа: изображение 960x275 рисуется как есть, без SDF-обрезки
    // под игровой бокс 960x80 — форма целиком берётся из текстуры (пламя + земля),
    // поэтому верхушка пламени над игровым боксом не отсекается.
    mediump vec2 uv = var_texcoord0.xy;

    // непрерывное колыхание только для пламени (выше чёрной кромки и земли):
    // flame — плавный переход от 0 (земля неподвижна) к 1 (область пламени);
    // у краёв текстуры искажение гасим, чтобы не появлялось растяжение
    mediump float flame = smoothstep(0.27, 0.42, uv.y);
    mediump float edge = smoothstep(0.0, 0.05, uv.x) * smoothstep(0.0, 0.05, 1.0 - uv.x);
    mediump float mask = flame * edge;
    mediump float t = anim_time.x;
    mediump float sway = sin(uv.x * 18.0 - t * 5.5) * 0.5
                       + sin(uv.x * 37.0 + t * 8.0) * 0.5;
    mediump float flick = 0.5 + 0.5 * sin(uv.x * 12.0 + t * 7.0);
    // сдвиг по X — языки пламени покачиваются влево/вправо,
    // выборка по Y только ниже текущей — пламя «тянется» вверх без обрезки
    uv.x += sway * 0.004 * mask;
    uv.y -= (0.004 + 0.006 * flick) * mask;

    mediump vec4 tint_pm = vec4(tint.xyz * tint.w, tint.w);
    out_fragColor = texture(texture_sampler, uv) * tint_pm;
}
