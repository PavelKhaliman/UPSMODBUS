<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class Voltage extends Model
{
    // Force MySQL connection regardless of default DB to avoid accidental sqlite fallback
    protected $connection = 'mysql';
    public $timestamps = false;

    protected $fillable = [
        'ups_id',
        'voltage',
        'timestamp',
    ];

    protected $casts = [
        'ups_id' => 'integer',
        'voltage' => 'float',
        'timestamp' => 'datetime',
    ];
}


