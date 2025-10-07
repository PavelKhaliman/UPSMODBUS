<?php

use Illuminate\Support\Facades\Route;
use Illuminate\Support\Facades\DB;
use App\Http\Controllers\VoltageController;

Route::get('/health', fn () => ['status' => 'ok']);

Route::post('/voltage', [VoltageController::class, 'store']);
Route::get('/voltages', [VoltageController::class, 'index']);

// Диагностика БД и быстрый вывод данных, минуя контроллер
Route::get('/dbinfo', function () {
    config(['database.default' => 'mysql']);
    DB::purge('mysql');
    DB::reconnect('mysql');
    $ok = null;
    try {
        $res = DB::connection('mysql')->select('SELECT 1 AS ok');
        $ok = $res[0]->ok ?? null;
    } catch (\Throwable $e) {
        $ok = 'error: ' . $e->getMessage();
    }
    return [
        'default' => config('database.default'),
        'host' => config('database.connections.mysql.host'),
        'database' => config('database.connections.mysql.database'),
        'username' => config('database.connections.mysql.username'),
        'ping' => $ok,
    ];
});

Route::get('/voltages2', function () {
    $limit = (int) (request()->query('limit', 5));
    if ($limit < 1 || $limit > 50000) { $limit = 5; }
    config(['database.default' => 'mysql']);
    DB::purge('mysql');
    DB::reconnect('mysql');
    return DB::connection('mysql')
        ->table('voltages')
        ->orderBy('timestamp', 'desc')
        ->limit($limit)
        ->get();
});



